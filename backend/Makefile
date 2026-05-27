.PHONY: proto-gen proto-lint proto-dep

proto-dep:
	cd proto && buf dep update

proto-gen: proto-dep
	cd proto && buf generate --template ../config/buf.gen.auth.yaml --path auth/v1
	cd proto && buf generate --template ../config/buf.gen.hello.yaml --path hello/v1

proto-gen-user: proto-dep
	cd proto && buf generate --template ../config/buf.gen.user.yaml --path user/v1

proto-gen-session: proto-dep
	cd proto && buf generate --template ../config/buf.gen.session.yaml --path session/v1

proto-gen-auction: proto-dep
	cd proto && buf generate --template ../config/buf.gen.auction.yaml --path common/v1 --path auction/v1

proto-lint:
	cd proto && buf lint
