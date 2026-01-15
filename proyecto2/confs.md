## Instalar ingress controler 

kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.12.1/deploy/static/provider/cloud/deploy.yaml

## Verificar que este listo 
kubectl get pods -n ingress-nginx

## Exponer controller con minikube 
minikube tunnel
m
## Obtener ip para el ingress ip.nip.io
kubectl get svc -n ingress-nginx ingress-nginx-controller

## Cambiar al docker de minikube 

eval $(minikube docker-env)

## Construir imagenes en local (moverse al directorio del dockerfile)

docker build -f DockerFile -t rust-api .

docker build -f DockerFile -t go-api .

docker build -f Dockerfile -t grpc-client .

docker build -f Dockerfile -t go-grpc-server-kafka .

docker build -f Dockerfile -t go-grpc-server-rabbit .

docker build -f DockerFile -t consumer-kafka .

docker build -f DockerFile -t consumer-rabbit .


## Crear Namespaces

kubectl create namespace ingress-data
kubectl create namespace kafka
kubectl create namespace rabbitmq
kubectl create namespace bds


## Deploy Kafka 

!cluster de kafka 
kubectl create -f 'https://strimzi.io/install/latest?namespace=kafka' -n kafka *

!revisar que se complete 
kubectl get pod -n kafka --watch


## Deploy de rabbitmq

kubectl apply -f https://github.com/rabbitmq/cluster-operator/releases/latest/download/cluster-operator.yml *
kubectl get pods -n rabbitmq-system


## aplicar yamls (moverse al directorio de los yamls)
kubectl apply -f kafka.yaml -n kafka *

kubectl apply -f kafka-topic.yaml *

kubectl apply -f rabbitmq.yaml *

kubectl apply -f redis.yaml *

kubectl apply -f valkey.yaml *

kubectl apply -f grafana.yaml *

kubectl apply -f services.yaml *

kubectl apply -f rust-api.yaml   *

kubectl apply -f api-grpc-go.yaml   *

kubectl apply -f grpc-server-kafka.yaml *

kubectl apply -f grpc-server-rabbit.yaml  *

kubectl apply -f consumer-kafka.yaml      *

kubectl apply -f consumer-rabbitmq.yaml   *

kubectl apply -f ingress.yaml


kubectl delete deployment rust-api -n ingress-data

kubectl delete deployment api-grpc-go -n ingress-data
kubectl delete deployment grpc-server-kafka -n ingress-data
kubectl delete deployment grpc-server-rabbit -n ingress-data
kubectl delete deployment consumer-kafka -n kafka



### acceder a grafana

kubectl get svc -n bds grafana-service
-external IP


## Push imagenes

docker login https://

docker tag rust-api /proj/rust-api:1.0.0
docker push /proj/rust-api:1.0.0       *

docker tag go-api /proj/go-api:1.0.0
docker push /proj/go-api:1.0.0         *

docker tag grpc-client /proj/grpc-client:1.0.1
docker push proj/grpc-client:1.0.1 

docker tag go-grpc-client /proj/go-grpc-client:1.0.1
docker push /proj/go-grpc-client:1.0.1    *

docker tag go-grpc-server-kafka /proj/go-grpc-server-kafka:1.0.0
docker push /proj/go-grpc-server-kafka:1.0.0     *

docker tag consumer-kafka /proj/consumer-kafka:1.0.0
docker push /proj/go-grpc-server-rabbit:1.0.0      *

docker tag consumer-kafka /proj/consumer-kafka:1.0.0
docker push /proj/consumer-kafka:1.0.0        *

docker tag consumer-rabbit 3/proj/consumer-rabbit:1.0.0
docker push /proj/consumer-rabbit:1.0.0     *


kubectl create secret docker-registry harbor-creds \
  --docker-server=\
  --docker-username=admin \
  --docker-password=Harbor12345 \