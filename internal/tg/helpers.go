package tg

import "go.uber.org/zap"

func (k authCmdKind) String() string {
	switch k {
	case cmdStartQR:
		return "start_qr"
	case cmdUsePhone:
		return "use_phone"
	case cmdSendCode:
		return "send_code"
	case cmdSubmitCode:
		return "submit_code"
	case cmdSubmitPassword:
		return "submit_password"
	case cmdSignUp:
		return "sign_up"
	case cmdResendCode:
		return "resend_code"
	default:
		return "unknown"
	}
}

func zapInt(key string, value int) zap.Field   { return zap.Int(key, value) }
func zapString(key, value string) zap.Field    { return zap.String(key, value) }
func zapErr(err error) zap.Field               { return zap.Error(err) }
func zapBool(key string, value bool) zap.Field { return zap.Bool(key, value) }
