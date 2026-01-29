#! /bin/bash

git reset --hard
git checkout dev
git pull origin dev
git submodule init
git submodule update

PROJECT="game"
GitReversion=`git rev-parse HEAD`
BuildTime=`date +'%Y.%m.%d.%H%M%S'`
BuildGoVersion=`go version`
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.gitReversion=${GitReversion}  -X 'main.buildTime=${BuildTime}' -X 'main.buildGoVersion=${BuildGoVersion}'" -o $PROJECT
upx $PROJECT

#外网服务器
scp  $PROJECT filbet@47.254.235.130:/home/filbet/fb/$PROJECT/${PROJECT}_br
ssh filbet@47.254.235.130 "sh /home/filbet/fb/${PROJECT}/vn.sh"
