#!/bin/bash
#go mod init terraform-validator
#go get github.com/hashicorp/hcl

docker build -t tf-validator:latest .

#NO EXEC
#docker run --rm tf-validator:latest


sudo docker run --rm -it \
  --entrypoint sh \
  tf-validator:latest \
  -c "terraform_validator --dry-run; exec sh"

#RUN APP
#go run golang-terraform/golang-terraform.go