package lib

type Env interface {
	GetAppEnv() string
	GetAppPort() string
	GetDBHost() string
	GetDBPort() string
	GetDBUser() string
	GetDBPass() string
	GetDBName() string
	GetDBSSLMode() string
}
