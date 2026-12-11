package ifood

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	. "pdv/tipos"
	"strings"
	"time"
)

const (
	BASE_URL    = "https://merchant-api.ifood.com.br"
	API_VERSION = "v1.0"
)

type ClienteHttp struct {
	HTTPClient *http.Client
}

func ClienteHttp_Create() *ClienteHttp {
	return &ClienteHttp{
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *ClienteHttp) F_Executa_Req(strMethod, strEndpoint, strAccessToken, strContentType string, rdrBody io.Reader) (respBody string, intRespStatus int, err error) {
	req, err := http.NewRequest(strMethod, strEndpoint, rdrBody)
	if err != nil {
		return "", 0, err
	}

	if strAccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+strAccessToken)
	}
	if strContentType != "" {
		req.Header.Set("Content-Type", strContentType)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", 0, err
	}

	defer resp.Body.Close()

	var strRespBody []byte
	strRespBody, err = io.ReadAll(resp.Body)

	return string(strRespBody), resp.StatusCode, err
}

func (c *ClienteHttp) F_Post_OrderStatus(strAccessToken, strOrderId string, strStatus string, strBody string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/orders/%s/%s", BASE_URL, strOrderId, strStatus)

	var strBodyReader io.Reader
	if strBody != "" {
		raw, err := json.Marshal(strBody)
		if err != nil {
			return "", 0, err
		}
		strBodyReader = bytes.NewReader(raw)
	}

	return c.F_Executa_Req(http.MethodPost, strEndpoint, strAccessToken, ContentType.JSON, strBodyReader)
}

func (c *ClienteHttp) f_Post_Token(strGrantType string, strClientId, strClientSecret, strAuthCode, strRefreshToken string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/authentication/%s/oauth/token", BASE_URL, API_VERSION)

	form := url.Values{}
	form.Set("grantType", strGrantType)
	form.Set("clientId", strClientId)
	form.Set("clientSecret", strClientSecret)
	if strAuthCode != "" {
		form.Set("authorizationCode", strAuthCode)
	}
	if strRefreshToken != "" {
		form.Set("refreshToken", strRefreshToken)
	}

	return c.F_Executa_Req(http.MethodPost, strEndpoint, "", ContentType.Form, strings.NewReader(form.Encode()))
}

func (c *ClienteHttp) F_Post_RefreshToken(strClientId, strClientSecret, strRefreshToken string) (strRespBody string, intRespStatus int, err error) {
	return c.f_Post_Token(GrantType.REFRESH_TOKEN, strClientId, strClientSecret, "", strRefreshToken)
}

func (c *ClienteHttp) F_Get_Merchants(strAccessToken string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/merchant/%s/merchants", BASE_URL, API_VERSION)
	return c.F_Executa_Req(http.MethodGet, strEndpoint, strAccessToken, "", nil)
}

func (c *ClienteHttp) F_Get_MerchantStatus(strAccessToken, strMerchantId string) (strRespBody string, intRespStatus int, err error) {
	strEndpoint := fmt.Sprintf("%s/merchant/%s/merchants/%s/status", BASE_URL, API_VERSION, strMerchantId)
	return c.F_Executa_Req(http.MethodGet, strEndpoint, strAccessToken, "", nil)
}
