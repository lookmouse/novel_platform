package service

import (
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func TestGetStrategy(t *testing.T) {
	type args struct {
		taskType int8
	}
	tests := []struct {
		name    string
		args    args
		want    NotificationStrategy
		wantErr bool
	}{
		{
			name:    "NewBookStrategy",
			args:    args{taskType: 1},
			want:    &NewBookStrategy{},
			wantErr: false,
		},
		{
			name:    "NewVolumeStrategy",
			args:    args{taskType: 11},
			want:    &NewVolumeStrategy{},
			wantErr: false,
		},
		{
			name:    "NewChapterStrategy",
			args:    args{taskType: 21},
			want:    &NewChapterStrategy{},
			wantErr: false,
		},
		{
			name:    "UpdateBookStrategy",
			args:    args{taskType: 4},
			want:    &UpdateBookStrategy{},
			wantErr: false,
		},
		{
			name:    "UpdateVolumeStrategy",
			args:    args{taskType: 14},
			want:    &UpdateVolumeStrategy{},
			wantErr: false,
		},
		{
			name:    "UpdateChapterStrategy",
			args:    args{taskType: 24},
			want:    &UpdateChapterStrategy{},
			wantErr: false,
		},
		{
			name:    "UnknownStrategy",
			args:    args{taskType: 99},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetStrategy(tt.args.taskType)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetStrategy() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetStrategy() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_formatContent(t *testing.T) {
	type args struct {
		actionName string
		res        *model.AuditResult
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "Success",
			args: args{
				actionName: "Test Action",
				res: &model.AuditResult{
					ID:     123,
					Result: 1,
				},
			},
			want: "尊敬的用户，您好！恭喜您，您提交的Test Action(任务id为:123), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
		{
			name: "Reject",
			args: args{
				actionName: "Test Action",
				res: &model.AuditResult{
					ID:             123,
					Result:         2,
					RejectedReason: "Violation",
				},
			},
			want: "尊敬的用户，您好！很抱歉，您提交的Test Action(任务id为:123), 未能通过审核，失败原因为:Violation。相信您稍稍修改后，一定会审核通过的~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatContent(tt.args.actionName, tt.args.res); got != tt.want {
				t.Errorf("formatContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewBookStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *NewBookStrategy
		want string
	}{
		{
			name: "Success",
			s:    &NewBookStrategy{},
			want: "新书创建审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("NewBookStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewBookStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *NewBookStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &NewBookStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的新书入库任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("NewBookStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewVolumeStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *NewVolumeStrategy
		want string
	}{
		{
			name: "Success",
			s:    &NewVolumeStrategy{},
			want: "新卷创建审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("NewVolumeStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewVolumeStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *NewVolumeStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &NewVolumeStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的新卷入库任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("NewVolumeStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewChapterStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *NewChapterStrategy
		want string
	}{
		{
			name: "Success",
			s:    &NewChapterStrategy{},
			want: "新章创建审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("NewChapterStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewChapterStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *NewChapterStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &NewChapterStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的新章入库任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("NewChapterStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateBookStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *UpdateBookStrategy
		want string
	}{
		{
			name: "Success",
			s:    &UpdateBookStrategy{},
			want: "书籍修改审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("UpdateBookStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateBookStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *UpdateBookStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &UpdateBookStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的书籍信息修改任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("UpdateBookStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateVolumeStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *UpdateVolumeStrategy
		want string
	}{
		{
			name: "Success",
			s:    &UpdateVolumeStrategy{},
			want: "卷修改审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("UpdateVolumeStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateVolumeStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *UpdateVolumeStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &UpdateVolumeStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的卷信息修改任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("UpdateVolumeStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateChapterStrategy_GetTitle(t *testing.T) {
	tests := []struct {
		name string
		s    *UpdateChapterStrategy
		want string
	}{
		{
			name: "Success",
			s:    &UpdateChapterStrategy{},
			want: "章节修改审核结果通知",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetTitle(); got != tt.want {
				t.Errorf("UpdateChapterStrategy.GetTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateChapterStrategy_GetContent(t *testing.T) {
	type args struct {
		res *model.AuditResult
	}
	tests := []struct {
		name string
		s    *UpdateChapterStrategy
		args args
		want string
	}{
		{
			name: "Success",
			s:    &UpdateChapterStrategy{},
			args: args{res: &model.AuditResult{ID: 1, Result: 1}},
			want: "尊敬的用户，您好！恭喜您，您提交的章节内容修改任务(任务id为:1), 已经审核通过~期待您创造出更多有价值的内容~~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.GetContent(tt.args.res); got != tt.want {
				t.Errorf("UpdateChapterStrategy.GetContent() = %v, want %v", got, tt.want)
			}
		})
	}
}
