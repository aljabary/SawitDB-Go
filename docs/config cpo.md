**SawitDB** used file `.cpo` as config file, eg: `config.cpo` to use it similar to `.env` file, here you can store all configuration variable for entire database.

## Config
To load configuration it is provided in `internal/config/config.go` below is an example:
```
    if err := config.LoadEnv("config.cpo"); err != nil {
		log.Fatal(err)
	}
```
## CPO vs ENV
you can use `.env` in service level such as to config the service like port, endpoint, IP etc. `.cpo` should be used for confi in database engine level like how to enabled/disabled feature, set path file storage, security, etc. `.cpo` similar to `.cfg` in Mysql