VERSION := $(shell cat VERSION)

.PHONY: all frontend backend docker

all: frontend backend

frontend:
	npm run build

backend:
	(cd backend && GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "-X github.com/larsa/pwa-counter/backend/internal/version.BackendVersion=$(VERSION)" -o ../counters-server ./cmd/server)

docker:
	docker build -t ctr-backend:$(VERSION) --build-arg VERSION=$(VERSION) backend/
