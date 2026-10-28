package model

import "novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"

var LoraPromptMap = map[faas_generate_picture.LoraType]string{
	faas_generate_picture.LoraType_default:   "",
	faas_generate_picture.LoraType_yell:      "yell,<lora:yell:1.0>",
	faas_generate_picture.LoraType_cyberpunk: "cyberpunk,<lora:cyberpunk:1.0>",
}
