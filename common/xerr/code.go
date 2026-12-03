package xerr

const (
	OK                  uint32 = 200
	PARAM_ERROR         uint32 = 4000
	SERVER_COMMON_ERROR uint32 = 100001
	DB_ERROR            uint32 = 100002
	DATA_NOT_EXIST      uint32 = 100003
	Unauthorized        uint32 = 100004
)

var (
	errorMap = initErrorCode()
)

// var errorCodeMap map[uint32]string

func initErrorCode() map[uint32]string {
	// 初始化全局错误码
	errorCodeMap := make(map[uint32]string)
	errorCodeMap[2000] = "OK"
	/// 请求
	errorCodeMap[PARAM_ERROR] = "请求参数错误"

	errorCodeMap[SERVER_COMMON_ERROR] = "服务器开小差啦,稍后再来试一试"
	errorCodeMap[DB_ERROR] = "服务器繁忙,请稍后再试"

	return errorCodeMap
}

func MapErrMsg(errcode uint32) string {
	if msg, ok := errorMap[errcode]; ok {
		return msg
	}
	return "服务器开小差啦,稍后再来试一试"
}
