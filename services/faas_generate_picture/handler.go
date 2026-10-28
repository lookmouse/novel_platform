package main

import (
	"context"
	faas_generate_picture "novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"novel_platform/faas_generate_picture/service"
)

// GeneratePictureServiceImpl implements the last service interface defined in the IDL.
type GeneratePictureServiceImpl struct {
	service service.Service
}

// GeneratePicture implements the GeneratePictureServiceImpl interface.
func (s *GeneratePictureServiceImpl) GeneratePicture(ctx context.Context, req *faas_generate_picture.GeneratePictureRequest) (resp *faas_generate_picture.GeneratePictureResponse, err error) {
	picUrl, err := s.service.GeneratePicture(ctx, req.GetLoraType(), req.GetDescription())
	if err != nil {
		return nil, err
	}
	resp = &faas_generate_picture.GeneratePictureResponse{
		ImageUrl: picUrl,
	}
	return
}

// GeneratePicProgress implements the GeneratePictureServiceImpl interface.
func (s *GeneratePictureServiceImpl) GeneratePicProgress(ctx context.Context) (resp *faas_generate_picture.GeneratePicProgressResponse, err error) {
	sdProgressResp, err := s.service.GetSDProgress(ctx)
	if err != nil {
		return nil, err
	}
	resp = &faas_generate_picture.GeneratePicProgressResponse{
		Progress: sdProgressResp.Progress,
		LeftTime: sdProgressResp.EtaRelative,
	}
	return
}
