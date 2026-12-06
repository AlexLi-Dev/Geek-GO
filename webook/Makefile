
# 定义变量
K8S_DIR := K8s

# 构建镜像
.PHONY: bk
bk:
	docker build -f Dockerfile -t webook:latest .

# 部署到 K8s
.PHONY: k8s-install
k8s-install:
	kubectl apply -f $(K8S_DIR)/ -R

# 删除 K8s 资源
.PHONY: k8s-delete
k8s-delete:
	kubectl delete -f $(K8S_DIR)/ -R

# 查看 K8s 状态
.PHONY: k8s-status
k8s-status:
	kubectl get all -n webook

# 生成 Wire 注入代码
.PHONY: wire
wire:
	@echo "\033[36m==> 开始生成 Wire 注入代码...\033[0m"
	@wire check ./ioc && wire ./ioc
	@echo "\033[32m==> 生成完成！\033[0m"

# 监听 Wire 自动生成
.PHONY: watch
watch:
	@echo "\033[36m==> 正在监听文件变动...\033[0m"
	@wire watch ./ioc

.PHONY: mock
mock:
	@echo "\033[36m==> 开始生成 Mock 代码...\033[0m"
	# 业务层
	mockgen -destination=internal/service/mocks/user.mock.go -package=svcmocks github.com/AlexLi-Dev/webook/internal/service UserServiceInterface
	mockgen -destination=internal/service/mocks/code.mock.go -package=svcmocks github.com/AlexLi-Dev/webook/internal/service CodeServiceInterface
	mockgen -destination=internal/repository/mocks/user.mock.go -package=repomocks github.com/AlexLi-Dev/webook/internal/repository UserRepository
	mockgen -destination=internal/repository/mocks/code.mock.go -package=repomocks github.com/AlexLi-Dev/webook/internal/repository CodeRepository
	@echo "\033[32m==> Mock 生成完成！\033[0m"
#	article
	mockgen -source=internal/service/article.go -destination=internal/service/mocks/article.mock.go -package=svcmocks
