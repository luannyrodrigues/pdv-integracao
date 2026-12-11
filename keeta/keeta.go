package keeta

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	BASE_URL = "https://open.mykeeta.com/api/open"
)

type contentType struct {
	JSON string
}

var ContentType = contentType{
	JSON: "application/json",
}

type orderStatus struct {
	CFM string
	RTP string
	DSP string
}

var OrderStatus = orderStatus{
	CFM: "confirm",
	RTP: "prepare",
	DSP: "dispatched",
}

type grantType struct {
	AUTHORIZATION_CODE string
	REFRESH_TOKEN      string
}

var GrantType = grantType{
	AUTHORIZATION_CODE: "authorization_code",
	REFRESH_TOKEN:      "refresh_token",
}

type ClienteHttp struct {
	HTTPClient *http.Client
}

func ClienteHttp_Create() *ClienteHttp {
	return &ClienteHttp{
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *ClienteHttp) f_Executa_Req(strMethod, strEndpoint, strContentType string, rdrBody io.Reader) (respBody string, intRespStatus int, err error) {
	req, err := http.NewRequest(strMethod, strEndpoint, rdrBody)
	if err != nil {
		return "", 0, err
	}

	if strContentType != "" {
		req.Header.Set("Content-Type", strContentType)
	} else {
		req.Header.Set("Content-Type", ContentType.JSON)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", 0, err
	}

	defer resp.Body.Close()

	var strRespBody []byte
	strRespBody, err = io.ReadAll(resp.Body)

	return string(strRespBody), resp.StatusCode, err
}

func f_Formata_ValorSig(v any) (string, error) {
	switch val := v.(type) {
	case string:
		return val, nil
	case int:
		return strconv.Itoa(val), nil
	case int64:
		return strconv.FormatInt(val, 10), nil
	case bool:
		return strconv.FormatBool(val), nil
	case json.RawMessage:
		trimmed := bytes.TrimSpace(val)
		if len(trimmed) > 0 && trimmed[0] == '"' {
			var strVal string
			if err := json.Unmarshal(trimmed, &strVal); err != nil {
				return "", err
			}
			return strVal, nil
		}
		var buf bytes.Buffer
		if err := json.Compact(&buf, trimmed); err != nil {
			return "", err
		}
		return buf.String(), nil
	default:
		raw, err := json.Marshal(val)
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
}

func f_Calcula_Sig(strEndpoint string, mapParams map[string]any, strAppSecret string) (string, error) {
	slcKeys := make([]string, 0, len(mapParams))
	for k := range mapParams {
		if k == "sig" {
			continue
		}
		slcKeys = append(slcKeys, k)
	}
	sort.Strings(slcKeys)

	slcPartes := make([]string, 0, len(slcKeys))
	for _, k := range slcKeys {
		strVal, err := f_Formata_ValorSig(mapParams[k])
		if err != nil {
			return "", err
		}
		slcPartes = append(slcPartes, fmt.Sprintf("%s=%s", k, strVal))
	}

	strPreSig := fmt.Sprintf("%s?%s%s", strEndpoint, strings.Join(slcPartes, "&"), strAppSecret)
	sum := sha256.Sum256([]byte(strPreSig))
	return hex.EncodeToString(sum[:]), nil
}

func (c *ClienteHttp) f_Post_Assinado(strEndpoint string, intAppId int64, strAppSecret, strAccessToken string, mapParams map[string]any) (strRespBody string, intRespStatus int, err error) {
	if mapParams == nil {
		mapParams = make(map[string]any)
	}

	mapParams["appId"] = intAppId
	mapParams["timestamp"] = time.Now().Unix()
	if strAccessToken != "" {
		mapParams["accessToken"] = strAccessToken
	}

	strSig, err := f_Calcula_Sig(strEndpoint, mapParams, strAppSecret)
	if err != nil {
		return "", 0, err
	}
	mapParams["sig"] = strSig

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(mapParams); err != nil {
		return "", 0, err
	}

	return c.f_Executa_Req(http.MethodPost, strEndpoint, ContentType.JSON, bytes.NewReader(bytes.TrimSpace(buf.Bytes())))
}

func (c *ClienteHttp) F_Post_OrderStatus(intAppId int64, strAppSecret, strAccessToken string, intOrderViewId, intShopId int64, strStatus string, strBody string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/order/%s", BASE_URL, strStatus)

	mapParams := map[string]any{
		"orderViewId": intOrderViewId,
		"shopId":      intShopId,
	}

	if strBody != "" {
		var mapExtra map[string]json.RawMessage
		if err := json.Unmarshal([]byte(strBody), &mapExtra); err != nil {
			return "", 0, err
		}
		for k, v := range mapExtra {
			mapParams[k] = v
		}
	}

	return c.f_Post_Assinado(strEndpoint, intAppId, strAppSecret, strAccessToken, mapParams)
}

func (c *ClienteHttp) fPost_Token(strGrantType string, intAppId int64, strAppSecret, strAuthCode, strRefreshToken string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/base/oauth/token", BASE_URL)

	mapParams := map[string]any{
		"grantType": strGrantType,
	}
	if strAuthCode != "" {
		mapParams["code"] = strAuthCode
	}
	if strRefreshToken != "" {
		mapParams["refreshToken"] = strRefreshToken
	}

	return c.f_Post_Assinado(strEndpoint, intAppId, strAppSecret, "", mapParams)
}

func (c *ClienteHttp) F_Post_RefreshToken(intAppId int64, strAppSecret, strRefreshToken string) (strRespBody string, intRespStatus int, err error) {
	return c.fPost_Token(GrantType.REFRESH_TOKEN, intAppId, strAppSecret, "", strRefreshToken)
}

func (c *ClienteHttp) F_Post_Merchants(intAppId int64, strAppSecret, strAccessToken string, intPageNum, intPageSize int) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/base/authorized/resource/get", BASE_URL)

	mapParams := map[string]any{
		"pageNum":  intPageNum,
		"pageSize": intPageSize,
	}

	return c.f_Post_Assinado(strEndpoint, intAppId, strAppSecret, strAccessToken, mapParams)
}

func (c *ClienteHttp) F_Post_MerchantStatus(intAppId int64, strAppSecret, strAccessToken string, intShopId int64) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/scm/shop/base/get", BASE_URL)

	mapParams := map[string]any{
		"shopId": intShopId,
	}

	return c.f_Post_Assinado(strEndpoint, intAppId, strAppSecret, strAccessToken, mapParams)
}
