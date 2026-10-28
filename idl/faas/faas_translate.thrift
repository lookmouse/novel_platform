struct TranslateRequest{
    1:string source_sentence
    2:string source_language
    3:string target_language
}
struct TranslateResponse{
    1:string translated_sentence
}
service TranslateService{
    TranslateResponse TranslateSentence(1:TranslateRequest req)
}