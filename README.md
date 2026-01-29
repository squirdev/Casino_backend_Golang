fb

## 切换到 main 分支
git checkout main

## 拉取 main 分支
git pull origin main

## 切换所有 submodule 的 main 分支
git submodule foreach 'git checkout main'

## 拉取所有 submodule 的 main 分支
git submodule foreach 'git pull origin main'

## 更新所有 submodule
git submodule update --init --recursive

## 提交所有 submodule 的 main 分支
git submodule foreach 'git add .'
git submodule foreach 'git commit -m "update submodule"'
git submodule foreach 'git push origin main'



