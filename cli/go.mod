module github.com/smtdfc/nagare/cli

go 1.27.4

require (
	github.com/smtdfc/nagare/pkgs/jwt v0.0.0
	github.com/smtdfc/nagare/pkgs/keypair v0.0.0
	github.com/smtdfc/nagare/pkgs/plugin/builder v0.0.0
	github.com/spf13/cobra v1.10.2
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/smtdfc/nagare/pkgs/helpers v0.0.0-20261115224324-89c7489f2a4b // indirect
	github.com/smtdfc/nagare/pkgs/plugin/metadata v0.0.0-20261115224324-89c7489f2a4b // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)

replace github.com/smtdfc/nagare/pkgs/plugin/builder => ../pkgs/plugin/builder

replace github.com/smtdfc/nagare/pkgs/keypair => ../pkgs/keypair

replace github.com/smtdfc/nagare/pkgs/jwt => ../pkgs/jwt
