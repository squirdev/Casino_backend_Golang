#! /bin/bash


git reset --hard
git checkout release
git pull origin release
git submodule init
git submodule update

DIR=$(dirname $(readlink -f $0))
PROJECT="game-http"
#PROJECT="game-callback"
#PROJECT="dkron-game"
GitReversion=`git rev-parse HEAD`
BuildTime=`date +'%Y.%m.%d.%H%M%S'`
BuildGoVersion=`go version`
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.gitReversion=${GitReversion}  -X 'main.buildTime=${BuildTime}' -X 'main.buildGoVersion=${BuildGoVersion}'" -o $PROJECT
zstd -k $PROJECT
ossutil cp -f ${PROJECT}".zst"  oss://code-fb/uat/backend/
ossutil ls oss://code-fb/uat/backend/
rm -rf ${PROJECT}".zst"
rm -rf ${PROJECT}
