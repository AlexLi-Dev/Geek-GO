K8S_DIR := K8s
bk:
	docker build -f Dockerfile -t webook:latest .

.PHONY: k8s-up
k8s-install:
	kubectl apply -f $(K8S_DIR)/ -R

.PHONY: k8s-down
k8s-delete:
	kubectl delete -f $(K8S_DIR)/ -R

.PHONY: k8s-status
k8s-status:
	kubectl get all -n webook
