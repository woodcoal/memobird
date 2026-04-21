package internal

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	BaseURL            = "https://w.memobird.cn"
	DBInterfaceURL    = BaseURL + "/cn/ashx/DBInterface.ashx"
	LoginPageURL      = BaseURL + "/cn/w/login.aspx"
	MailListPageURL   = BaseURL + "/cn/w/mailList.html"
	CookiesFileName   = "cookies.json"
	DeviceListFileName = "devices.json"
)

var (
	httpClient *http.Client
)

func init() {
	httpClient = &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}
}

// checkCode 检查响应码是否为成功
func checkCode(code any) bool {
	switch v := code.(type) {
	case int:
		return v == 1
	case string:
		return v == "1"
	case float64:
		return v == 1
	}
	return false
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	DataType    string `json:"DataType"`
	UserCode    string `json:"userCode"`
	UserPwd    string `json:"strUserPwd"`
}

// LoginResponse 登录响应结构
type LoginResponse struct {
	Flag     int    `json:"flag"`
	Code     any   `json:"code"`
	Message  string `json:"message"`
	Obj      LoginInfo `json:"obj"`
	Parameter string `json:"parameter"`
}

// LoginInfo 登录信息
type LoginInfo struct {
	Parameter string `json:"parameter"`
	SysDate  string `json:"sysDate"`
}

// PrintRequest 打印请求结构
type PrintRequest struct {
	DataType      string `json:"DataType"`
	FromUserName string `json:"fromUserName"`
	ToUserId     string `json:"toUserId"`
	ToUserName   string `json:"toUserName"`
	GUIDList     string `json:"guidList"`
	PrintContent string `json:"printContent"`
}

// PrintResponse 打印响应结构
type PrintResponse struct {
	Flag    int    `json:"flag"`
	Code    any   `json:"code"`
	Message string `json:"message"`
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	Flag    int         `json:"flag"`
	Code    any        `json:"code"`
	Message string      `json:"message"`
	Obj     interface{} `json:"obj"`
}

// Device 设备信息
type Device struct {
	DeviceName   string `json:"deviceName"`
	GUID         string `json:"GUID"`
	DeviceStatus int    `json:"deviceStatus"`
}

// CachedCookies 缓存的 cookies
type CachedCookies struct {
	Cookies    string    `json:"cookies"`
	ExpireAt  int64     `json:"expireAt"`
}

// DoLogin 执行登录
func DoLogin(userCode, userPwd string) (*CachedCookies, error) {
	data := url.Values{}
	data.Set("DataType", "webLogin")
	data.Set("userCode", userCode)
	data.Set("strUserPwd", userPwd)

	req, err := http.NewRequest("POST", DBInterfaceURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
	req.Header.Set("Referer", LoginPageURL)
	req.Header.Set("Origin", BaseURL)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var loginResp LoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, body: %s", err, string(body))
	}

	// 支持 flag 和 code 两种响应格式
	if !checkCode(loginResp.Code) {
		return nil, fmt.Errorf("登录失败: code=%v, message=%s", loginResp.Code, loginResp.Message)
	}

	// 解析返回的 parameter (它是 URL 编码后 Base64 编码的 JSON)
	paramJSON, err := url.QueryUnescape(loginResp.Parameter)
	if err != nil {
		return nil, fmt.Errorf("URL 解码失败: %w", err)
	}

	paramBytes, err := base64.StdEncoding.DecodeString(paramJSON)
	if err != nil {
		return nil, fmt.Errorf("Base64 解码失败: %w", err)
	}
	innerJSON := string(paramBytes)

	var paramObj map[string]interface{}
	if err := json.Unmarshal([]byte(innerJSON), &paramObj); err != nil {
		return nil, fmt.Errorf("解析 parameter JSON 失败: %w", err)
	}

	innerParam, _ := paramObj["parameter"].(string)
	innerSysDate, _ := paramObj["sysDate"].(string)

	// 构建 logininfo JSON
	loginInfoJSON := fmt.Sprintf(`{"parameter":"%s","sysDate":"%s"}`, innerParam, innerSysDate)
	hmac := "89821C24963E7344"
	now := time.Now().Unix()
	cookies := fmt.Sprintf(`login_usercode=%s; logininfo=%s; HMACCOUNT=%s; Hm_lvt_59aad787213b16e527096091d46a954f=%d; Hm_lpvt_59aad787213b16e527096091d46a954f=%d; Hm_lvt_a9a6bf87ab35a417ba42136c7dd8c109=%d; Hm_lpvt_a9a6bf87ab35a417ba42136c7dd8c109=%d`,
		userCode, loginInfoJSON, hmac, now, now, now, now)

	// 缓存到文件
	cached := &CachedCookies{
		Cookies: cookies,
		ExpireAt: time.Now().Add(7 * 24 * time.Hour).Unix(),
	}

	if err := saveCookies(cached); err != nil {
		return nil, fmt.Errorf("保存 cookies 失败: %w", err)
	}

	return cached, nil
}

// extractCookiesFromResponse 从响应中提取需要的 cookies
func extractCookiesFromResponse(resp *http.Response, parameter string) string {
	var cookieParts []string

	// 从 Set-Cookie 头中提取需要的字段
	for _, c := range resp.Header["Set-Cookie"] {
		parts := strings.Split(c, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "Hm_lvt_") ||
			   strings.HasPrefix(part, "Hm_lpvt_") ||
			   strings.HasPrefix(part, "HMACCOUNT=") ||
			   strings.HasPrefix(part, "login_usercode=") {
				cookieParts = append(cookieParts, part)
			}
		}
	}

	// 添加 logininfo cookie（使用响应中的 parameter）
	if parameter != "" {
		loginInfo := fmt.Sprintf(`logininfo={\"parameter\":\"%s\",\"sysDate\":\"%s\"}`,
			parameter, time.Now().Format("2006-01-02 15:04:05"))
		cookieParts = append(cookieParts, loginInfo)
	}

	return strings.Join(cookieParts, "; ")
}

// GetUserInfo 获取用户信息和设备列表
func GetUserInfo(cookies string) (string, error) {
	timestamp := time.Now().UnixMilli()
	apiURL := fmt.Sprintf("%s?DataType=LoginWeb&t=%d", DBInterfaceURL, timestamp)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
	req.Header.Set("Referer", MailListPageURL)
	req.Header.Set("Cookie", cookies)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取用户信息失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var userInfoResp UserInfoResponse
	if err := json.Unmarshal(body, &userInfoResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err, string(body))
	}

	if !checkCode(userInfoResp.Code) {
		return "", fmt.Errorf("获取用户信息失败: code=%v, message=%s", userInfoResp.Code, userInfoResp.Message)
	}

	return string(body), nil
}

// QRCodeResponse 二维码生成响应
type QRCodeResponse struct {
	Flag    int    `json:"flag"`
	Code    any   `json:"code"`
	Message string `json:"message"`
	ImgURL  string `json:"imgUrl"`
}

// CreateQRCode 生成二维码图片URL
func CreateQRCode(cookies, content string) (string, error) {
	apiURL := fmt.Sprintf("%s?DataType=CreateQRCode&qrContent=%s&t=%d",
		DBInterfaceURL, url.QueryEscape(content), time.Now().UnixMilli())

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
	req.Header.Set("Referer", MailListPageURL)
	req.Header.Set("Cookie", cookies)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var qrResp QRCodeResponse
	if err := json.Unmarshal(body, &qrResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err, string(body))
	}

	if !checkCode(qrResp.Code) {
		return "", fmt.Errorf("生成二维码失败: code=%v, message=%s", qrResp.Code, qrResp.Message)
	}

	return qrResp.ImgURL, nil
}

// PrintContent 打印内容
func PrintContent(cookies, printContent string, deviceIndex int) error {
	userInfo, err := GetUserInfo(cookies)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(userInfo), &resp); err != nil {
		return fmt.Errorf("解析用户信息失败: %w", err)
	}

	userId, _ := resp["userId"].(string)
	userName, _ := resp["userName"].(string)

	smartCores, ok := resp["smartCores"].([]interface{})
	if !ok || len(smartCores) == 0 {
		return fmt.Errorf("未找到设备列表")
	}

	if deviceIndex < 0 || deviceIndex >= len(smartCores) {
		return fmt.Errorf("设备索引无效，请使用 memobird status 查看可用设备")
	}

	device := smartCores[deviceIndex].(map[string]interface{})
	smartGuid, _ := device["smartGuid"].(string)

	toUserId := userId
	guidList := smartGuid
	fromUserName := userName
	toUserName := "我"

	data := url.Values{}
	data.Set("DataType", "PrintPaper")
	data.Set("fromUserName", url.QueryEscape(fromUserName))
	data.Set("toUserId", toUserId)
	data.Set("toUserName", url.QueryEscape(toUserName))
	data.Set("guidList", guidList)
	data.Set("printContent", url.QueryEscape(printContent))
	data.Set("t", fmt.Sprintf("%d", time.Now().UnixMilli()))

	req, err := http.NewRequest("POST", DBInterfaceURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
	req.Header.Set("Referer", MailListPageURL)
	req.Header.Set("Cookie", cookies)

	// 第一次提交（咕咕机接口 bug，需要提交两次才生效）
	_, err = httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("打印请求失败: %w", err)
	}

	// 第二次提交
	req2, err := http.NewRequest("POST", DBInterfaceURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req2.Header.Set("X-Requested-With", "XMLHttpRequest")
	req2.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
	req2.Header.Set("Referer", MailListPageURL)
	req2.Header.Set("Cookie", cookies)

	resp2, err := httpClient.Do(req2)
	if err != nil {
		return fmt.Errorf("打印请求失败: %w", err)
	}
	defer resp2.Body.Close()

	body, err := io.ReadAll(resp2.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	var printResult PrintResponse
	if err := json.Unmarshal(body, &printResult); err != nil {
		return fmt.Errorf("解析响应失败: %w", err, string(body))
	}

	if !checkCode(printResult.Code) {
		return fmt.Errorf("打印失败: code=%v, message=%s", printResult.Code, printResult.Message)
	}

	return nil
}

// loadCookies 从文件加载 cookies
func LoadCookies() (*CachedCookies, error) {
	configDir := GetConfigDir()
	filePath := configDir + "/" + CookiesFileName

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var cookies CachedCookies
	if err := json.Unmarshal(data, &cookies); err != nil {
		return nil, err
	}

	return &cookies, nil
}

// saveCookies 保存 cookies 到文件
func saveCookies(cookies *CachedCookies) error {
	configDir := GetConfigDir()
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	filePath := configDir + "/" + CookiesFileName
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// GetConfigDir 获取配置目录路径
func GetConfigDir() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "."
	}
	return home + "/.memobird"
}

// IsCookiesValid 检查 cookies 是否有效
func IsCookiesValid(cookies string) bool {
	return cookies != ""
}