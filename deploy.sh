#! /bin/bash

git reset --hard
git checkout release
git pull origin release
git submodule init
git submodule update

DIR=$(dirname $(readlink -f $0))
PROJECT="game"
GitReversion=`git rev-parse HEAD`
BuildTime=`date +'%Y.%m.%d.%H%M%S'`
BuildGoVersion=`go version`
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.gitReversion=${GitReversion}  -X 'main.buildTime=${BuildTime}' -X 'main.buildGoVersion=${BuildGoVersion}'" -o $PROJECT
upx $PROJECT

#推送发布仓库
cd /Users/jimmybran/fb/fb_release

git reset --hard
git checkout ${PROJECT}
git pull origin ${PROJECT}
mv ${DIR}/${PROJECT} /Users/jimmybran/fb/fb_release/${PROJECT}
git commit -am "${GitReversion}"
git push