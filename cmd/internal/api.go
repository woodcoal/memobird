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
	CookiesFileName   = "config.json"
)

var (
	httpClient     *http.Client
	doubleInterval = 1 * time.Minute // 超过此时间间隔则双次打印
)

func init() {
	httpClient = &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
			DisableKeepAlives: true,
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

// Config 缓存的配置
type Config struct {
	Cookies       string            `json:"cookies"`
	ExpireAt     int64            `json:"expireAt"`
	UserInfo     *CachedUserInfo   `json:"userInfo"`
	LastPrintAt  int64            `json:"lastPrintAt"` // 上次打印时间戳（Unix）
}

// CachedUserInfo 缓存的用户和设备信息
type CachedUserInfo struct {
	UserId     string `json:"userId"`
	UserName   string `json:"userName"`
	UserCode   string `json:"userCode"`
	SmartCores []DeviceInfo `json:"smartCores"`
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	SmartGuid string `json:"smartGuid"`
	SmartName string `json:"smartName"`
}

// DoLogin 执行登录
func DoLogin(userCode, userPwd string) (*Config, error) {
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
	cookies := fmt.Sprintf(`login_usercode=%s; logininfo=%s;`, userCode, loginInfoJSON )

	// 获取用户信息
	userInfo, err := GetUserInfo(cookies)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	// 解析用户信息
	var userInfoMap map[string]interface{}
	if err := json.Unmarshal([]byte(userInfo), &userInfoMap); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %w", err)
	}

	userId, _ := userInfoMap["userId"].(string)
	userName, _ := userInfoMap["userName"].(string)

	smartCores := make([]DeviceInfo, 0)
	if sc, ok := userInfoMap["smartCores"].([]interface{}); ok {
		for _, s := range sc {
			if device, ok := s.(map[string]interface{}); ok {
				smartCores = append(smartCores, DeviceInfo{
					SmartGuid: device["smartGuid"].(string),
					SmartName: device["smartName"].(string),
				})
			}
		}
	}

	// 缓存到文件
	config := &Config{
		Cookies: cookies,
		ExpireAt: time.Now().Add(7 * 24 * time.Hour).Unix(),
		UserInfo: &CachedUserInfo{
			UserId:     userId,
			UserName:   userName,
			UserCode:   userCode,
			SmartCores: smartCores,
		},
	}

	if err := saveConfig(config); err != nil {
		return nil, fmt.Errorf("保存配置失败: %w", err)
	}

	return config, nil
}

// extractCookiesFromResponse 从响应中提取需要的 cookies
func extractCookiesFromResponse(resp *http.Response, parameter string) string {
	var cookieParts []string

	// 从 Set-Cookie 头中提取需要的字段
	for _, c := range resp.Header["Set-Cookie"] {
		parts := strings.Split(c, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "login_usercode=") {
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
		return "", fmt.Errorf("解析响应失败: %w", err)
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
	ImgURL  string `json:"qrImgUrl"`
}

// CreateQRCode 生成二维码图片URL
func CreateQRCode(userCode, content string) (string, error) {
	config, err := LoadConfig()
	if err != nil {
		return "", fmt.Errorf("请先登录: %w", err)
	}
	cookies := config.Cookies
	_ = userCode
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
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if !checkCode(qrResp.Code) {
		return "", fmt.Errorf("生成二维码失败: code=%v, message=%s", qrResp.Code, qrResp.Message)
	}

	return qrResp.ImgURL, nil
}

// doPrint 执行打印请求（始终双次提交）
func doPrint(cookies string, data url.Values) error {
	return doPrintWithDouble(cookies, data, true)
}

// doPrintWithDouble 执行打印请求，needDouble 为 true 时提交两次，否则提交一次
func doPrintWithDouble(cookies string, data url.Values, needDouble bool) error {
	headers := []string{
		"Content-Type: application/x-www-form-urlencoded; charset=UTF-8",
		"X-Requested-With: XMLHttpRequest",
		"User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
		"Referer: " + MailListPageURL,
		"Cookie: " + cookies,
	}

	count := 1
	if needDouble {
		count = 2
	}

	for i := 0; i < count; i++ {
		req, err := http.NewRequest("POST", DBInterfaceURL, strings.NewReader(data.Encode()))
		if err != nil {
			return fmt.Errorf("创建请求失败: %w", err)
		}

		for _, h := range headers {
			parts := strings.SplitN(h, ": ", 2)
			req.Header.Set(parts[0], parts[1])
		}

		resp, err := httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("打印请求失败: %w", err)
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		var printResult PrintResponse
		json.Unmarshal(body, &printResult)

		// 最后一次请求失败才报错（双次时第一次失败不影响）
		if !checkCode(printResult.Code) && i == count-1 {
			return fmt.Errorf("打印失败: code=%v, message=%s", printResult.Code, printResult.Message)
		}
	}

	return nil
}

// ShouldDoublePrint 判断是否需要双次打印（间隔超过阈值则返回 true）
func ShouldDoublePrint() bool {
	config, err := LoadConfig()
	if err != nil {
		return true // 无法加载配置，默认双次
	}
	if config.LastPrintAt == 0 {
		return true // 从未打印过，需要双次
	}
	lastPrintTime := time.Unix(config.LastPrintAt, 0)
	return time.Since(lastPrintTime) > doubleInterval
}

// PrintText 打印文本（使用缓存的 cookies，根据间隔决定单次/双次）
func PrintText(userId, userName, smartGuid, printContent string) error {
	config, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("请先登录: %w", err)
	}
	cookies := config.Cookies

	needDouble := ShouldDoublePrint()

	// 更新打印时间并保存
	config.LastPrintAt = time.Now().Unix()
	if err := saveConfig(config); err != nil {
		return fmt.Errorf("保存配置失败: %w", err)
	}

	return PrintTextWithDouble(cookies, userId, userName, smartGuid, printContent, needDouble)
}

// PrintTextWithDouble 打印文本（显式指定是否双次）
func PrintTextWithDouble(cookies, userId, userName, smartGuid, printContent string, needDouble bool) error {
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
	data.Set("printContent", printContent)
	data.Set("t", fmt.Sprintf("%d", time.Now().UnixMilli()))

	return doPrintWithDouble(cookies, data, needDouble)
}

// PrintTextDirect 直接打印文本（传入 cookies，不使用缓存，始终双次）
func PrintTextDirect(cookies, userId, userName, smartGuid, printContent string) error {
	return PrintTextWithDouble(cookies, userId, userName, smartGuid, printContent, true)
}

// LoadConfig 从文件加载配置
func LoadConfig() (*Config, error) {
	configDir := GetConfigDir()
	filePath := configDir + "/" + CookiesFileName

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// saveConfig 保存配置到文件
func saveConfig(config *Config) error {
	configDir := GetConfigDir()
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	filePath := configDir + "/" + CookiesFileName
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// GetUserInfo 从缓存获取用户信息
func GetCachedUserInfo() (*CachedUserInfo, error) {
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	if config.UserInfo == nil {
		return nil, fmt.Errorf("未登录或用户信息已失效")
	}
	return config.UserInfo, nil
}

// GetDeviceList 获取设备列表
func GetDeviceList() ([]DeviceInfo, error) {
	userInfo, err := GetCachedUserInfo()
	if err != nil {
		return nil, err
	}
	return userInfo.SmartCores, nil
}

// RefreshConfig 强制刷新配置（重新登录获取用户信息和设备列表）
func RefreshConfig() error {
	config, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("请先登录: %w", err)
	}

	userCode := config.UserInfo.UserCode
	if userCode == "" {
		return fmt.Errorf("用户信息失效，请重新登录")
	}

	// 解析 logininfo 获取账号信息
	cookies := config.Cookies
	userInfo, err := GetUserInfo(cookies)
	if err != nil {
		return fmt.Errorf("刷新用户信息失败: %w", err)
	}

	var userInfoMap map[string]interface{}
	if err := json.Unmarshal([]byte(userInfo), &userInfoMap); err != nil {
		return fmt.Errorf("解析用户信息失败: %w", err)
	}

	userId, _ := userInfoMap["userId"].(string)
	userName, _ := userInfoMap["userName"].(string)

	smartCores := make([]DeviceInfo, 0)
	if sc, ok := userInfoMap["smartCores"].([]interface{}); ok {
		for _, s := range sc {
			if device, ok := s.(map[string]interface{}); ok {
				smartCores = append(smartCores, DeviceInfo{
					SmartGuid: device["smartGuid"].(string),
					SmartName: device["smartName"].(string),
				})
			}
		}
	}

	config.UserInfo = &CachedUserInfo{
		UserId:     userId,
		UserName:   userName,
		UserCode:   userCode,
		SmartCores: smartCores,
	}

	return saveConfig(config)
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