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
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}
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
	Message  string `json:"message"`
	Obj      LoginInfo `json:"obj"`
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
	Flag     int    `json:"flag"`
	Message string `json:"message"`
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	Flag    int         `json:"flag"`
	Message string      `json:"message"`
	Obj    interface{} `json:"obj"`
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
		return nil, fmt.Errorf("解析响应失败: %w", err, string(body))
	}

	if loginResp.Flag != 1 {
		return nil, fmt.Errorf("登录失败: %s", loginResp.Message)
	}

	// 从响应中提取 cookies
	cookies := extractCookiesFromResponse(resp)
	if cookies == "" {
		return nil, fmt.Errorf("无法获取登录凭证")
	}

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
func extractCookiesFromResponse(resp *http.Response) string {
	var cookieParts []string

	// 从 Set-Cookie 头中提取需要的字段
	for _, c := range resp.Header["Set-Cookie"] {
		// 提取 Hm_lvt_xxx, Hm_lpvt_xxx, HMACCOUNT, login_usercode, logininfo
		parts := strings.Split(c, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "Hm_lvt_") ||
			   strings.HasPrefix(part, "Hm_lpvt_") ||
			   strings.HasPrefix(part, "HMACCOUNT=") ||
			   strings.HasPrefix(part, "login_usercode=") ||
			   strings.HasPrefix(part, "logininfo=") {
				cookieParts = append(cookieParts, part)
			}
		}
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

	if userInfoResp.Flag != 1 {
		return "", fmt.Errorf("获取用户信息失败: %s", userInfoResp.Message)
	}

	return string(body), nil
}

// PrintContent 打印内容（支持 HTML）
func PrintContent(cookies, printContent string) error {
	// 先获取用户信息和设备列表来获取必要的参数
	userInfo, err := GetUserInfo(cookies)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}

	// 解析获取 toUserId 和 guidList
	var userInfoResp UserInfoResponse
	if err := json.Unmarshal([]byte(userInfo), &userInfoResp); err != nil {
		return fmt.Errorf("解析用户信息失败: %w", err)
	}

	// 提取 toUserId 和 guidList（从 Obj 中获取）
	objMap, ok := userInfoResp.Obj.(map[string]interface{})
	if !ok {
		return fmt.Errorf("无法解析用户信息结构")
	}

	// 转换为 JSON 字符串用于 Base64 编码
	toUserIdJSON, _ := json.Marshal(map[string]interface{}{
		"parameter": objMap["token"],
		"sysDate":   time.Now().Format("2006-01-02 15:04:05"),
	})
	toUserId := base64.StdEncoding.EncodeToString(toUserIdJSON)

	guidList := objMap["guidList"]
	if guidList == nil {
		return fmt.Errorf("未找到设备列表")
	}
	guidListJSON, _ := json.Marshal(guidList)
	guidListEncoded := base64.StdEncoding.EncodeToString(guidListJSON)

	// 从 userInfo 中获取 fromUserName
	fromUserName := ""
	if name, ok := objMap["userName"]; ok {
		fromUserName = name.(string)
	}

	toUserName := "我"

	// 构建打印请求
	data := url.Values{}
	data.Set("DataType", "PrintPaper")
	data.Set("fromUserName", url.QueryEscape(fromUserName))
	data.Set("toUserId", toUserId)
	data.Set("toUserName", url.QueryEscape(toUserName))
	data.Set("guidList", guidListEncoded)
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

	// 第一次打印
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("打印请求失败: %w", err)
	}
	resp.Body.Close()

	// 第二次打印（咕咕机接口 bug，需要提交两次）
	resp2, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("打印请求失败: %w", err)
	}
	defer resp2.Body.Close()

	body, err := io.ReadAll(resp2.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	var printResp PrintResponse
	if err := json.Unmarshal(body, &printResp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err, string(body))
	}

	if printResp.Flag != 1 {
		return fmt.Errorf("打印失败: %s", printResp.Message)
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