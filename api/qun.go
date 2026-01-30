package api

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	urls "net/url"
	"strconv"
	"strings"

	"qqpan/global"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Errno int         `json:"erron"`
	Msg   string      `json:"msg"`
	Data  interface{} `json:"data,omitempty"`
}

func GetSubStr(str, leftStr, rightStr string) string {
	left := strings.Index(str, leftStr)
	if left == -1 {
		return ""
	}
	right := strings.Index(str[left:], rightStr)
	if right == -1 {
		return ""
	}
	right += left
	if left < 0 || right < left {
		return ""
	}
	left += len(leftStr)
	return str[left:right]
}

func uniord(str string) int {
	if len(str) == 1 {
		return int(str[0])
	}
	r := []rune(str)[0]
	return int(r)
}

func getBianma(str string) string {
	var result []string
	for _, r := range str {
		result = append(result, strconv.Itoa(int(r)))
	}
	return strings.Join(result, ",")
}

func ll(v, n uint64) uint64 {
	t := (v & 0xFFFFFFFF) << (n & 0x1F)
	if t&0x80000000 != 0 {
		return t | 0xFFFFFFFF00000000
	}
	return t & 0xFFFFFFFF
}

func getBkn(skey string) int {
	var t uint64 = 5381
	o := len(skey)
	for n := 0; n < o; n++ {
		t += ll(t, 5)
		charCode, _ := strconv.Atoi(getBianma(string(skey[n])))
		t += uint64(charCode)
	}
	t = t & 0x7FFFFFFF
	return int(t)
}

func httpPost(url string, data urls.Values, headers map[string]string) (string, error) {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	req, err := http.NewRequest("POST", url, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func httpGet(url string, headers map[string]string) (string, error) {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func GetGroupList(c *gin.Context) {
	qq := global.CookieData.Uin
	skey := global.CookieData.Skey
	pskey := global.CookieData.PSkey

	if qq == "" || skey == "" || pskey == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	bkn := getBkn(skey)
	if bkn == 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	userAgent := c.Request.UserAgent()
	headers := map[string]string{
		"User-Agent": userAgent,
		"Cookie":     fmt.Sprintf("uin=%s;skey=%s;p_uin=%s;p_skey=%s", qq, skey, qq, pskey),
	}

	url := fmt.Sprintf("https://qun.qq.com/cgi-bin/qun_mgr/get_group_list?bkn=%s", strconv.Itoa(bkn))
	respBody, err := httpGet(url, headers)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "请求失败：" + err.Error(),
		})
		return
	}

	var result map[string]interface{}
	err = json.Unmarshal([]byte(respBody), &result)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "解析数据失败：" + err.Error(),
		})
		return
	}

	if ec, ok := result["ec"].(float64); ok && ec != 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "参数有误",
		})
		return
	}

	dataResp := map[string]interface{}{
		"join":   result["join"],
		"manage": result["manage"],
		"create": result["create"],
	}

	c.JSON(http.StatusOK, Response{
		Errno: 0,
		Msg:   "OK",
		Data:  dataResp,
	})
}

func GetGroupFile(c *gin.Context) {
	qq := global.CookieData.Uin
	skey := global.CookieData.Skey
	pskey := global.CookieData.PSkey
	gc := c.Query("qun")
	dir := c.Query("dir")

	if qq == "" || skey == "" || pskey == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	if gc == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "参数有误",
		})
		return
	}

	bkn := getBkn(skey)
	if bkn == 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	if dir == "" {
		dir = "%2F"
	}

	userAgent := c.Request.UserAgent()
	headers := map[string]string{
		"User-Agent": userAgent,
		"Cookie":     fmt.Sprintf("uin=%s;skey=%s;p_uin=%s;p_skey=%s", qq, skey, qq, pskey),
	}

	reqURL := fmt.Sprintf(
		"https://pan.qun.qq.com/cgi-bin/group_file/get_file_list?src=qpan&gc=%s&bkn=%d&folder_id=%s&start_index=0&cnt=30",
		gc, bkn, dir,
	)

	respBody, err := httpGet(reqURL, headers)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "请求失败：" + err.Error(),
		})
		return
	}

	var result map[string]interface{}
	err = json.Unmarshal([]byte(respBody), &result)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "解析数据失败：" + err.Error(),
		})
		return
	}

	if ec, ok := result["ec"].(float64); ok && ec != 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -7,
			Msg:   "无权限访问该群文件",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Errno: 0,
		Msg:   "OK",
		Data:  result["file_list"],
	})
}

func GetFileDownloadURL(c *gin.Context) {
	qq := global.CookieData.Uin
	skey := global.CookieData.Skey
	pskey := global.CookieData.PSkey
	gc := c.Query("qun")
	fid := c.Query("fid")

	if qq == "" || skey == "" || pskey == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	if gc == "" || fid == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "参数有误",
		})
		return
	}

	bkn := getBkn(skey)
	if bkn == 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -6,
			Msg:   "意外的登录信息",
		})
		return
	}

	userAgent := c.Request.UserAgent()
	headers := map[string]string{
		"User-Agent": userAgent,
		"Cookie":     fmt.Sprintf("uin=%s;skey=%s;p_uin=%s;p_skey=%s", qq, skey, qq, pskey),
	}

	reqURL := fmt.Sprintf(
		"https://pan.qun.qq.com/cgi-bin/group_share_get_downurl?uin=%s&groupid=%s&pa=/102%s&g_tk=%d",
		qq, gc, fid, bkn,
	)

	respBody, err := httpGet(reqURL, headers)
	fmt.Printf("%v", respBody)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "请求失败：" + err.Error(),
		})
		return
	}

	dataStr := GetSubStr(respBody, "Callback(", ");")
	if dataStr == "" {
		c.JSON(http.StatusOK, Response{
			Errno: -7,
			Msg:   "无权限访问该文件",
		})
		return
	}

	var result map[string]interface{}
	err = json.Unmarshal([]byte(dataStr), &result)
	if err != nil {
		c.JSON(http.StatusOK, Response{
			Errno: -1,
			Msg:   "解析数据失败：" + err.Error(),
		})
		return
	}

	if code, ok := result["code"].(float64); ok && code != 0 {
		c.JSON(http.StatusOK, Response{
			Errno: -7,
			Msg:   "无权限访问该文件",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Errno: 0,
		Msg:   "OK",
		Data:  result["data"],
	})
}

func QunFileAPI(c *gin.Context) {
	moth := c.Query("moth")

	switch moth {
	case "getlist":
		GetGroupList(c)
	case "getfile":
		GetGroupFile(c)
	default:
		GetFileDownloadURL(c)
	}
}
