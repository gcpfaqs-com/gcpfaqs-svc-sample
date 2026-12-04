start-db:
	bash bin/database/start.sh

stop-db:
	bash bin/database/stop.sh

start-rest:
	bash bin/app/start-rest.sh

start-grpc:
	bash bin/app/start-grpc.sh

tests:
	bash bin/app/tests.sh

proto:
	bash bin/app/proto.sh	