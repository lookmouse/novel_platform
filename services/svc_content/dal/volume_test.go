package dal

import (
	"context"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_dal_GetVolumesByBookId(t *testing.T) {
	type args struct {
		ctx     context.Context
		bookId  int64
		showAll bool
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Volume
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetVolumesByBookId(tt.args.ctx, tt.args.bookId, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetVolumesByBookId() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetVolumesByBookId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_CreateNewVolume(t *testing.T) {
	type args struct {
		ctx    context.Context
		volume *model.Volume
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.Volume
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.CreateNewVolume(tt.args.ctx, tt.args.volume)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.CreateNewVolume() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.CreateNewVolume() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetVolumeLastOrder(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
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
			got, err := tt.d.GetVolumeLastOrder(tt.args.ctx, tt.args.bookId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetVolumeLastOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("dal.GetVolumeLastOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_DeleteVolumeById(t *testing.T) {
	type args struct {
		ctx      context.Context
		volumeId int64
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
			if err := tt.d.DeleteVolumeById(tt.args.ctx, tt.args.volumeId); (err != nil) != tt.wantErr {
				t.Errorf("dal.DeleteVolumeById() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_GetVolumeById(t *testing.T) {
	type args struct {
		ctx      context.Context
		volumeId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.Volume
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetVolumeById(tt.args.ctx, tt.args.volumeId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetVolumeById() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetVolumeById() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_ModifyVolumeMeta(t *testing.T) {
	type args struct {
		ctx    context.Context
		volume *model.Volume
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
			if err := tt.d.ModifyVolumeMeta(tt.args.ctx, tt.args.volume); (err != nil) != tt.wantErr {
				t.Errorf("dal.ModifyVolumeMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_GetVolumeIdByChapterId(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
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
			got, err := tt.d.GetVolumeIdByChapterId(tt.args.ctx, tt.args.chapterId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetVolumeIdByChapterId() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("dal.GetVolumeIdByChapterId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_UpdateVolumeTitle(t *testing.T) {
	type args struct {
		ctx      context.Context
		volumeId int64
		title    string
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
			if err := tt.d.UpdateVolumeTitle(tt.args.ctx, tt.args.volumeId, tt.args.title); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateVolumeTitle() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
