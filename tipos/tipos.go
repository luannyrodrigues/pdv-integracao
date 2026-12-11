package tipos

type contentType struct {
	JSON string
	Form string
}

var ContentType = contentType{
	JSON: "application/json",
	Form: "application/x-www-form-urlencoded",
}

type orderStatus struct {
	CFM string
	STP string
	RTP string
	DSP string
}

var OrderStatus = orderStatus{
	CFM: "confirm",
	STP: "startPreparation",
	RTP: "readyToPickup",
	DSP: "dispatch",
}

var OrderStatusKeeta = orderStatus{
	CFM: "confirm",
	RTP: "prepare",
	DSP: "dispatched",
}

type grantType struct {
	CLIENT_CREDENTIALS string
	AUTHORIZATION_CODE string
	REFRESH_TOKEN      string
}

var GrantType = grantType{
	CLIENT_CREDENTIALS: "client_credentials",
	AUTHORIZATION_CODE: "authorization_code",
	REFRESH_TOKEN:      "refresh_token",
}

type merchantOperation struct {
	DELIVERY string
	TAKEOUT  string
	INDOOR   string
}

var MerchantOperation = merchantOperation{
	DELIVERY: "DELIVERY",
	TAKEOUT:  "TAKEOUT",
	INDOOR:   "INDOOR",
}
