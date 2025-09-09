IMAGE_TAG=$$(date +%Y%m%d%H%M)
install: 
	echo "building with tag ${IMAGE_TAG}"
	docker build -t registry.fdsa.site/redis-test:${IMAGE_TAG} ./ -f Dockerfile
	docker push  registry.fdsa.site/redis-test:${IMAGE_TAG}
	echo "########################## diff #########################"
	kubectl diff -f redis-test.yaml || true
	echo "########################## diff #########################"
	kubectl set image deployment/redis-test redis-test=registry.fdsa.site/redis-test:${IMAGE_TAG}
