package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ultrazg/xyz/utils"
)

type SendCodeRequestBody struct {
	MobilePhoneNumber  string `form:"mobilePhoneNumber" json:"mobilePhoneNumber"`
	AreaCode           string `form:"areaCode" json:"areaCode"`
	CaptchaVerifyParam string `form:"captchaVerifyParam" json:"captchaVerifyParam"`
}

// SendCode 发送短信验证码
var SendCode = func(ctx *gin.Context) {
	var params SendCodeRequestBody

	err := ctx.ShouldBind(&params)
	if err != nil {
		utils.ReturnBadRequest(ctx, err)

		return
	}

	if params.MobilePhoneNumber == "" {
		utils.ReturnBadRequest(ctx, nil)

		return
	}

	if params.AreaCode == "" {
		params.AreaCode = "+86"
	}

	p := map[string]any{
		"mobilePhoneNumber": params.MobilePhoneNumber,
		"areaCode":          params.AreaCode,
	}
	if params.CaptchaVerifyParam != "" {
		p["captchaVerifyParam"] = params.CaptchaVerifyParam
	}
	// podcaster-api.xiaoyuzhoufm.com/v1/auth/send-code returns 404 now.
	// The live endpoint is the app API below. It still requires a slider
	// captcha: without captchaVerifyParam it answers 400 code 1003
	// ("empty captchaVerifyParam"). The caller should complete the captcha
	// in the official app and pass captchaVerifyParam, or request the code
	// in the official app and log in with /login instead.
	url := "https://api.xiaoyuzhoufm.com/v1/auth/sendCode"
	headers := map[string]string{
		"Host":                        "api.xiaoyuzhoufm.com",
		"User-Agent":                  "Xiaoyuzhou/2.57.1 (build:1576; iOS 17.4.1)",
		"Market":                      "AppStore",
		"App-BuildNo":                 "1576",
		"OS":                          "ios",
		"Manufacturer":                "Apple",
		"BundleID":                    "app.podcast.cosmos",
		"Connection":                  "keep-alive",
		"abtest-info":                 "{\"old_user_discovery_feed\":\"enable\"}",
		"Accept-Language":             "zh-Hant-HK;q=1.0, zh-Hans-CN;q=0.9",
		"Model":                       "iPhone14,2",
		"app-permissions":             "4",
		"Accept":                      "*/*",
		"Content-Type":                "application/json",
		"App-Version":                 "2.57.1",
		"WifiConnected":               "true",
		"OS-Version":                  "17.4.1",
		"x-custom-xiaoyuzhou-app-dev": "",
	}

	res, code, err := utils.Request(url, http.MethodPost, p, headers)
	if err != nil {
		ctx.JSON(code, gin.H{
			"code": code,
			"msg":  utils.GetMsg(code),
			"data": err.Error(),
		})

		log.Println(url, code, utils.GetMsg(code))

		return
	}

	utils.ReturnJson(res, ctx)
}
