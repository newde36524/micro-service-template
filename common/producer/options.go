package producer

type Option func(*ProducerSrv)

func newDefault() *ProducerSrv {
	return &ProducerSrv{
		retryLimit:   15, //max retry times
		timeout:      20, //8 seconds
		errorHandler: &DefaultErrorHandler{},
	}
}

func WithRetryLimit(retryLimit int8) Option {
	return func(srv *ProducerSrv) {
		srv.retryLimit = retryLimit
	}
}

func WithErrorHandler(errorHandler ErrorHandler) Option {
	return func(srv *ProducerSrv) {
		srv.errorHandler = errorHandler
	}
}

func WithTimeout(timeout int32) Option {
	return func(srv *ProducerSrv) {
		srv.timeout = timeout
	}
}
