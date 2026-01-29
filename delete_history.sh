#! /bin/bash

git reset --hard
git pull
git submodule init
git submodule update --remote
go mod tidy
go get -u
git checkout --orphan newBranch
git add -A
git commit -am "game service"
git branch -D main
git branch -m main
git push -f origin main
git push --set-upstream origin main
