package service

import (
	"context"
	"encoding/json"
	"novel_platform/svc_content/dal"
	"novel_platform/svc_content/model"
	"regexp"
	"time"
)

const (
	auditStatusPass   int8 = 1
	auditStatusReject int8 = 2
)

func selectedSnapshot(result int8, preContent, newContent string) string {
	if result == auditStatusPass {
		return newContent
	}
	return preContent
}

type UpdateBookStrategy struct {
	dal dal.DAL
}

func (u UpdateBookStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	if msg.Result != auditStatusPass && msg.Result != auditStatusReject {
		return nil
	}
	var snap model.BookSnapshot
	raw := selectedSnapshot(msg.Result, msg.PreContent, msg.NewContent)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return err
	}
	return u.dal.UpdateBookPublicFields(ctx, msg.ResourceID, map[string]interface{}{
		"book_name":   snap.BookName,
		"cover_uri":   snap.CoverURI,
		"category_id": snap.Category,
		"description": snap.Intro,
		"updated_at":  time.Now(),
	})
}

type UpdateVolumeStrategy struct {
	dal dal.DAL
}

func (u UpdateVolumeStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	if msg.Result != auditStatusPass && msg.Result != auditStatusReject {
		return nil
	}
	var snap model.VolumeSnapshot
	raw := selectedSnapshot(msg.Result, msg.PreContent, msg.NewContent)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return err
	}
	if snap.VolumeName == "" {
		return nil
	}
	return u.dal.UpdateVolumeTitle(ctx, msg.ResourceID, snap.VolumeName)
}

type UpdateChapterStrategy struct {
	dal      dal.DAL
	mongoDal dal.MongoDal
}

func (u UpdateChapterStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	if msg.Result != auditStatusPass && msg.Result != auditStatusReject {
		return nil
	}
	var snap model.ChapterSnapshot
	raw := selectedSnapshot(msg.Result, msg.PreContent, msg.NewContent)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return err
	}
	chapter, err := u.dal.GetChapterByChapterId(ctx, msg.ResourceID)
	if err != nil {
		return err
	}
	if snap.ChapterContent != "" {
		if err := u.mongoDal.UpdateChapter(ctx, chapter.MongoContentID, snap.ChapterContent); err != nil {
			return err
		}
	}
	wordCount := snap.WordCount
	if wordCount <= 0 {
		wordCount = int64(len([]rune(regexp.MustCompile(`\s+`).ReplaceAllString(snap.ChapterContent, ""))))
	}
	updates := map[string]interface{}{}
	if snap.ChapterName != "" {
		updates["title"] = snap.ChapterName
	}
	if wordCount > 0 {
		updates["word_count"] = wordCount
	}
	return u.dal.UpdateChapterPublicFields(ctx, msg.ResourceID, updates)
}
