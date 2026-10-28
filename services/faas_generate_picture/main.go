package main

import (
	"log"
	faas_generate_picture "novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture/generatepictureservice"
	"novel_platform/faas_generate_picture/service"
)

func main() {
	s := service.Init()
	h := new(GeneratePictureServiceImpl)
	h.service = s
	svr := faas_generate_picture.NewServer(h)
	err := svr.Run()
	if err != nil {
		log.Println(err.Error())
	}
}
