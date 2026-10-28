package main

import (
	faas_translate "novel_platform/faas_translate/kitex_gen/faas_translate/translateservice"
	"novel_platform/faas_translate/service"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
)

func main() {
	s := service.Init()
	h := new(TranslateServiceImpl)
	h.service = s
	svr := faas_translate.NewServer(h)
	err := svr.Run()
	if err != nil {
		log.Errorf(err.Error())
	}
}
