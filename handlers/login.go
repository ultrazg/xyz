package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ultrazg/xyz/utils"
)

type LoginWithSMSRequestBody struct {
	AreaCode          string `form:"areaCode" json:"areaCode"`
	VerifyCode        string `form:"verifyCode" json:"verifyCode"`
	MobilePhoneNumber string `form:"mobilePhoneNumber" json:"mobilePhoneNumber"`
}

type LoginWithSMSResponseBody struct {
	Data struct {
		User struct {
			Type   string `json:"type"`
			UID    string `json:"uid"`
			Avatar struct {
				Picture struct {
					PicURL       string `json:"picUrl"`
					LargePicURL  string `json:"largePicUrl"`
					MiddlePicURL string `json:"middlePicUrl"`
					SmallPicURL  string `json:"smallPicUrl"`
					ThumbnailURL string `json:"thumbnailUrl"`
					Format       string `json:"format"`
					Width        int    `json:"width"`
					Height       int    `json:"height"`
				} `json:"picture"`
			} `json:"avatar"`
			Nickname      string `json:"nickname"`
			IsNicknameSet bool   `json:"isNicknameSet"`
			Bio           string `json:"bio"`
			Gender        string `json:"gender"`
			IsCancelled   bool   `json:"isCancelled"`
			ReadTrackInfo struct {
			} `json:"readTrackInfo"`
			IPLoc          string `json:"ipLoc"`
			BirthYear      int    `json:"birthYear"`
			Industry       string `json:"industry"`
			WechatUserInfo struct {
				NickName string `json:"nickName"`
			} `json:"wechatUserInfo"`
			PhoneNumber struct {
				MobilePhoneNumber string `json:"mobilePhoneNumber"`
				AreaCode          string `json:"areaCode"`
			} `json:"phoneNumber"`
			PhoneNumberNeeded bool `json:"phoneNumberNeeded"`
			JikeUserInfo      struct {
				Nickname string `json:"nickname"`
			} `json:"jikeUserInfo"`
			IsBlockedByViewer bool `json:"isBlockedByViewer"`
		} `json:"user"`
	} `json:"data"`
}

// Login 登录认证
var Login = func(ctx *gin.Context) {
	var params LoginWithSMSRequestBody

	err := ctx.ShouldBind(&params)
	if err != nil {
		utils.ReturnBadRequest(ctx, err)

		return
	}

	if params.VerifyCode == "" || params.MobilePhoneNumber == "" {
		utils.ReturnBadRequest(ctx, nil)

		return
	}

	if params.AreaCode == "" {
		params.AreaCode = "+86"
	}

	p := map[string]any{
		"areaCode":          params.AreaCode,
		"verifyCode":        params.VerifyCode,
		"mobilePhoneNumber": params.MobilePhoneNumber,
	}

	// podcaster-api.xiaoyuzhoufm.com/v1/auth/login-with-sms returns 404 now.
	// The live endpoint is the app API below. It accepts a code requested
	// in the official app, so /sendCode failing on the slider captcha does
	// not block login.
	url := "https://api.xiaoyuzhoufm.com/v1/auth/loginOrSignUpWithSMS"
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

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("Error reading response body:", err)
		ctx.JSON(http.StatusBadGateway, gin.H{
			"code": http.StatusBadGateway,
			"msg":  utils.GetMsg(http.StatusBadGateway),
			"data": "failed to read upstream login response",
		})

		return
	}

	var data LoginWithSMSResponseBody
	err = json.Unmarshal(body, &data)
	if err != nil {
		log.Println("Error parsing response body:", err)
		ctx.JSON(http.StatusBadGateway, gin.H{
			"code": http.StatusBadGateway,
			"msg":  utils.GetMsg(http.StatusBadGateway),
			"data": "failed to parse upstream login response",
		})

		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  utils.GetMsg(http.StatusOK),
		"data": gin.H{
			"data":                 data.Data.User,
			"x-jike-access-token":  res.Header.Get("x-jike-access-token"),
			"x-jike-refresh-token": res.Header.Get("x-jike-refresh-token"),
		},
	})
}
