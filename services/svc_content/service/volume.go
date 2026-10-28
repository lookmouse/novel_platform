package service

import (
	"context"
	"encoding/json"
	"fmt"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/mq/producer"
	"strconv"
	"time"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"github.com/google/uuid"
)

func (s *service) CreateVolume(ctx context.Context, req *svc_content.CreateVolumeRequest) error {
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	order, err := s.dal.GetVolumeLastOrder(ctx, bookId)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	volume := &model.Volume{
		BookID: bookId,
		Title:  req.Title,
		//新卷+1
		OrderNum:  order + 1,
		Status:    0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	volume, err = s.dal.CreateNewVolume(ctx, volume)
	if err != nil {
		err = fmt.Errorf("新卷创建失败,err: %v", err.Error())
		return err
	}
	//创建的内容序列化
	newContentSnap := &model.VolumeSnapshot{
		VolumeName: volume.Title,
	}
	newContentBytes, _ := json.Marshal(newContentSnap)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: volume.ID,
		TaskType:   11,
		UserID:     req.AuthorId,
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		klog.Errorf("MQ发送失败，开始回滚数据库,volumeId: %v, err: %v", volume.ID, err.Error())
		err = s.dal.DeleteVolumeById(ctx, volume.ID)
		if err != nil {
			klog.Errorf("CRITICAL: 数据库回滚失败，⚠️请手动处理脏数据！VolumeId: %d, Error: %v", volume.ID, err.Error())
		}
		return err
	}
	return nil

}

func (s *service) UpdateVolume(ctx context.Context, req *svc_content.UpdateVolumeRequest) (*svc_content.BaseResponse, error) {
	volume, err := s.dal.GetVolumeById(ctx, req.GetVolumeId())
	if err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	if volume == nil {
		return &svc_content.BaseResponse{Code: consts.StatusNotFound, Message: "volume not found"}, nil
	}
	if req.GetTitle() == "" || req.GetTitle() == volume.Title {
		return &svc_content.BaseResponse{Code: 0, Message: "no change"}, nil
	}
	preSnapshot := &model.VolumeSnapshot{VolumeName: volume.Title}
	newSnapshot := &model.VolumeSnapshot{VolumeName: req.GetTitle()}
	preContentBytes, _ := json.Marshal(preSnapshot)
	newContentBytes, _ := json.Marshal(newSnapshot)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: volume.ID,
		TaskType:   14,
		UserID:     req.GetAuthorId(),
		PreContent: string(preContentBytes),
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	return &svc_content.BaseResponse{Code: 0, Message: "submit success"}, nil
}

// 修改
func (s *service) ModifyVolumeMeta(ctx context.Context, newVolume model.Volume) error {
	if newVolume.BookID == 0 {
		return fmt.Errorf("修改volume信息失败，volumeID为空")
	}
	update := false
	oldVolume, err := s.dal.GetVolumeById(ctx, newVolume.BookID)
	if err != nil {
		return fmt.Errorf("获取卷的原有信息失败,err: %v", err.Error())
	}

	if len(newVolume.Title) == 0 && newVolume.Title != oldVolume.Title {
		oldVolume.Title = newVolume.Title
		update = true
	}
	if newVolume.Status != oldVolume.Status {
		oldVolume.Status = newVolume.Status
		update = true
	}
	if !update {
		return nil
	}
	err = s.dal.ModifyVolumeMeta(ctx, oldVolume)
	if err != nil {
		return fmt.Errorf("修改卷信息失败,err: %v", err.Error())
	}
	return nil
}
