What all is tried in this excersice

1. colima install
2. container creation using : colima start --cpu 4 --memory 8 --disk 40
3. Container create using kind : kind create cluster --config kind-config.yaml --name kind-cluster
   kind-config.yaml is present in repo    
4. services/api folder is for the web-api go code.
5. getUser.go
    a. create postgress db connection with psql micro-service
    b. Listen on getUserHandle API: /api/user
        This actually reads data from psql db and return in JSON format
6. db.go: Creates psql DB connection
7. Dockerfile:
    Docker image creation and pushing ieg to docker
8. k8s/postgres-service.yaml:
    postgress deployment and service initi under kind-cluster
9. k8s/api-deployment.yaml:
    api image which is created by Dockerfile, deploy that to kind-cluster as 'go-api-deployment" and "go-api-service"

Postgress DB data entry
This work is done manually by doing ssh to pqsl db
   docker exec -it go_microservice_db psql -U micro_user -d micro_service_db
Create table inside DB and inserted the values manually

Once all deployment is up and running i had to create the tunnel in MAC terminl t ypass colima's VM port forwarding so that mac terminal can directly talk to go-api application
    kubectl port-forward svc/go-api-service 8080:8080