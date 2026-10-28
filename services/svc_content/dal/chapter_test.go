package dal

import (
	"context"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_dal_GetChaptersByVolumeId(t *testing.T) {
	type args struct {
		ctx      context.Context
		volumeId int64
		showAll  bool
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Chapter
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetChaptersByVolumeId(tt.args.ctx, tt.args.volumeId, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetChaptersByVolumeId() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetChaptersByVolumeId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetChapterByChapterId(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.Chapter
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetChapterByChapterId(tt.args.ctx, tt.args.chapterId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetChapterByChapterId() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetChapterByChapterId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetPreOrNextChapterIdByChapterId(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
		category  int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetPreOrNextChapterIdByChapterId(tt.args.ctx, tt.args.chapterId, tt.args.category)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetPreOrNextChapterIdByChapterId() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("dal.GetPreOrNextChapterIdByChapterId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetChapterLastOrder(t *testing.T) {
	type args struct {
		ctx      context.Context
		volumeId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetChapterLastOrder(tt.args.ctx, tt.args.volumeId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetChapterLastOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("dal.GetChapterLastOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_CreateNewChapter(t *testing.T) {
	type args struct {
		ctx     context.Context
		chapter *model.Chapter
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.CreateNewChapter(tt.args.ctx, tt.args.chapter); (err != nil) != tt.wantErr {
				t.Errorf("dal.CreateNewChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_DeleteChapterById(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.DeleteChapterById(tt.args.ctx, tt.args.chapterId); (err != nil) != tt.wantErr {
				t.Errorf("dal.DeleteChapterById() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_ModifyChapterMeta(t *testing.T) {
	type args struct {
		ctx     context.Context
		chapter *model.Chapter
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.ModifyChapterMeta(tt.args.ctx, tt.args.chapter); (err != nil) != tt.wantErr {
				t.Errorf("dal.ModifyChapterMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_UpdateChapterPublicFields(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
		updates   map[string]interface{}
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.UpdateChapterPublicFields(tt.args.ctx, tt.args.chapterId, tt.args.updates); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateChapterPublicFields() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
