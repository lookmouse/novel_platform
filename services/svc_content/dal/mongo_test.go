// services/svc_content/dal/mongo_dal.go

package dal

import (
	"context"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
)

func TestNewMongoDal(t *testing.T) {
	type args struct {
		db *mongo.Database
	}
	tests := []struct {
		name string
		args args
		want MongoDal
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewMongoDal(tt.args.db); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewMongoDal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mongoDal_GetChapterContent(t *testing.T) {
	type args struct {
		ctx   context.Context
		hexId string
	}
	tests := []struct {
		name    string
		m       *mongoDal
		args    args
		want    string
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.GetChapterContent(tt.args.ctx, tt.args.hexId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("mongoDal.GetChapterContent() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("mongoDal.GetChapterContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mongoDal_CreateChapter(t *testing.T) {
	type args struct {
		ctx     context.Context
		content string
	}
	tests := []struct {
		name    string
		m       *mongoDal
		args    args
		want    string
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.CreateChapter(tt.args.ctx, tt.args.content)
			if (err != nil) != tt.wantErr {
				t.Fatalf("mongoDal.CreateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("mongoDal.CreateChapter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mongoDal_UpdateChapter(t *testing.T) {
	type args struct {
		ctx     context.Context
		hexId   string
		content string
	}
	tests := []struct {
		name    string
		m       *mongoDal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.UpdateChapter(tt.args.ctx, tt.args.hexId, tt.args.content); (err != nil) != tt.wantErr {
				t.Errorf("mongoDal.UpdateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_mongoDal_BindChapterId(t *testing.T) {
	type args struct {
		ctx       context.Context
		hexId     string
		chapterId int64
	}
	tests := []struct {
		name    string
		m       *mongoDal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.BindChapterId(tt.args.ctx, tt.args.hexId, tt.args.chapterId); (err != nil) != tt.wantErr {
				t.Errorf("mongoDal.BindChapterId() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
