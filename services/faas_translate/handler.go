package main

import (
	"context"
	faas_translate "novel_platform/faas_translate/kitex_gen/faas_translate"
	"novel_platform/faas_translate/service"
)

// TranslateServiceImpl implements the last service interface defined in the IDL.
type TranslateServiceImpl struct {
	service service.Service
}

// TranslateSentence implements the TranslateServiceImpl interface.
func (h *TranslateServiceImpl) TranslateSentence(ctx context.Context, req *faas_translate.TranslateRequest) (resp *faas_translate.TranslateResponse, err error) {
	translatedSentence, err := h.service.TranslateSentence(ctx, &req.SourceSentence, &req.SourceLanguage, &req.TargetLanguage)
	if err != nil {
		return nil, err
	}
	resp = &faas_translate.TranslateResponse{
		TranslatedSentence: translatedSentence,
	}
	return
}
