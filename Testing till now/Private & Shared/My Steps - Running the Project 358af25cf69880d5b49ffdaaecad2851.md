# My Steps - Running the Project

---

- Since I deleted everything in Minikube ( The Whole Minikube itslef ) → I have lost all of the stuff & Configurations as well.

- First Getting Ingress

```jsx
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube addons enable ingress
💡  ingress is an addon maintained by Kubernetes. For any concerns contact minikube on GitHub.
You can view the list of minikube maintainers at: https://github.com/kubernetes/minikube/blob/master/OWNERS
💡  After the addon is enabled, please run "minikube tunnel" and your ingress resources would be available at "127.0.0.1"
    ▪ Using image registry.k8s.io/ingress-nginx/controller:v1.13.2
    ▪ Using image registry.k8s.io/ingress-nginx/kube-webhook-certgen:v1.6.2
    ▪ Using image registry.k8s.io/ingress-nginx/kube-webhook-certgen:v1.6.2
🔎  Verifying ingress addon...
🌟  The 'ingress' addon is enabled
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Loading the Images we have build → into the Minikube

```python
# Load Docker image into Minikube
minikube image load devopsee/workspace-base:latest

# Load workspace-node image into Minikube
minikube image load devopsee/workspace-node:latest

# Load image into Minikube (this takes a minute)
minikube image load devopsee/workspace-python:latest

# Verify Image Load
minikube image ls | Select-String "devopsee"
```

- Output

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image load devopsee/workspace-base:latest
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image load devopsee/workspace-node:latest
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image load devopsee/workspace-python:latest
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image ls | Select-String "devopsee"

docker.io/devopsee/workspace-python:latest
docker.io/devopsee/workspace-node:latest
docker.io/devopsee/workspace-base:latest

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Run minikube Tunnel - in another terminal & keep it Open

```python
PS C:\Users\PrajwalRaj> minikube tunnel
✅  Tunnel successfully started

📌  NOTE: Please do not close this terminal as this process must stay alive for the tunnel to be accessible ...

```

#### Install the CRD

```python
cd "C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE"

# Apply just the CRD first
kubectl apply -f k8s/operator/crd.yaml
```

**Verify its creation**

```powershell
# You should see "workspaces.devopsee.io"
kubectl get crd | Select-String "devopsee"

```

Output:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl apply -f k8s/operator/crd.yaml
customresourcedefinition.apiextensions.k8s.io/workspaces.devopsee.io created
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get crd
NAME                     CREATED AT
webapps.mycompany.com    2026-05-05T10:23:25Z
workspaces.devopsee.io   2026-05-06T09:20:34Z
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

### Step 4: Load Operator Image into Minikube & Verify its load

```powershell
minikube image load devopsee/workspace-operator:latest
```

gvd

Output

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image load devopsee/workspace-operator:latest

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> minikube image ls | Select-String "devopsee"

docker.io/devopsee/workspace-python:latest
docker.io/devopsee/workspace-operator:latest
docker.io/devopsee/workspace-node:latest
docker.io/devopsee/workspace-base:latest

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

---

### Step 5: Deploy the Operator

```powershell
cd "C:\\Users\\PrajwalRaj\\Desktop\\DevOpsee Proje\\Cloud IDE"

# Deploy everything (namespace, RBAC, deployment)
kubectl apply -k k8s/operator/

```

Ouput:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl apply -k k8s/operator/
namespace/devopsee-system created
namespace/devopsee-workspaces created
customresourcedefinition.apiextensions.k8s.io/workspaces.devopsee.io configured
serviceaccount/workspace-operator created
clusterrole.rbac.authorization.k8s.io/workspace-operator-role created
clusterrolebinding.rbac.authorization.k8s.io/workspace-operator-rolebinding created
deployment.apps/workspace-operator created
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Verify Everything

- First, Verify Both Namespace Creation

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ns
NAME                  STATUS   AGE
default               Active   23h
devopsee-system       Active   90s
devopsee-workspaces   Active   90s
ingress-nginx         Active   20m
kube-node-lease       Active   23h
kube-public           Active   23h
kube-system           Active   23h
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Verify the operator is running

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods -n devopsee-system
NAME                                  READY   STATUS    RESTARTS   AGE
workspace-operator-678bb757f7-f786m   1/1     Running   0          3m4s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Check all its other details:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl describe pods -n devopsee-system
Name:             workspace-operator-678bb757f7-f786m
Namespace:        devopsee-system
Priority:         0
Service Account:  workspace-operator
Node:             minikube/192.168.49.2
Start Time:       Wed, 06 May 2026 14:56:05 +0530
Labels:           app.kubernetes.io/component=operator
                  app.kubernetes.io/managed-by=kustomize
                  app.kubernetes.io/name=workspace-operator
                  app.kubernetes.io/part-of=devopsee
                  pod-template-hash=678bb757f7
Annotations:      <none>
Status:           Running
IP:               10.244.0.6
IPs:
  IP:           10.244.0.6
Controlled By:  ReplicaSet/workspace-operator-678bb757f7
Containers:
  operator:
    Container ID:  docker://08ffe730cc7ec686ded84918917a8b0649046396592b889a821c0bb5d4df6139
    Image:         devopsee/workspace-operator:latest
    Image ID:      docker://sha256:ac88886f8f77d4080d6e31882063fb42e53af85f131d66dbdafc990cdcb1d7ce
    Ports:         8080/TCP, 8081/TCP
    Host Ports:    0/TCP, 0/TCP
    Args:
      --metrics-bind-address=:8080
      --health-probe-bind-address=:8081
      --leader-elect=false
    State:          Running
      Started:      Wed, 06 May 2026 14:56:06 +0530
    Ready:          True
    Restart Count:  0
    Limits:
      cpu:     500m
      memory:  256Mi
    Requests:
      cpu:        100m
      memory:     64Mi
    Liveness:     http-get http://:8081/healthz delay=15s timeout=1s period=20s #success=1 #failure=3
    Readiness:    http-get http://:8081/readyz delay=5s timeout=1s period=10s #success=1 #failure=3
    Environment:  <none>
    Mounts:
      /var/run/secrets/kubernetes.io/serviceaccount from kube-api-access-mj9df (ro)
Conditions:
  Type                        Status
  PodReadyToStartContainers   True
  Initialized                 True
  Ready                       True
  ContainersReady             True
  PodScheduled                True
Volumes:
  kube-api-access-mj9df:
    Type:                    Projected (a volume that contains injected data from multiple sources)
    TokenExpirationSeconds:  3607
    ConfigMapName:           kube-root-ca.crt
    ConfigMapOptional:       <nil>
    DownwardAPI:             true
QoS Class:                   Burstable
Node-Selectors:              <none>
Tolerations:                 op=Exists
Events:
  Type    Reason     Age    From               Message
  ----    ------     ----   ----               -------
  Normal  Scheduled  3m32s  default-scheduler  Successfully assigned devopsee-system/workspace-operator-678bb757f7-f786m to minikube
  Normal  Pulled     3m31s  kubelet            Container image "devopsee/workspace-operator:latest" already present on machine
  Normal  Created    3m31s  kubelet            Created container: operator
  Normal  Started    3m31s  kubelet            Started container operator
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Get Everything of “devopsee-system” namespace

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get all -n devopsee-system
NAME                                      READY   STATUS    RESTARTS   AGE
pod/workspace-operator-678bb757f7-f786m   1/1     Running   0          4m26s

NAME                                 READY   UP-TO-DATE   AVAILABLE   AGE
deployment.apps/workspace-operator   1/1     1            1           4m26s

NAME                                            DESIRED   CURRENT   READY   AGE
replicaset.apps/workspace-operator-678bb757f7   1         1         1       4m26s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Describe its Deployments:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl describe deployment -n devopsee-system
Name:                   workspace-operator
Namespace:              devopsee-system
CreationTimestamp:      Wed, 06 May 2026 14:56:05 +0530
Labels:                 app.kubernetes.io/component=operator
                        app.kubernetes.io/managed-by=kustomize
                        app.kubernetes.io/name=workspace-operator
                        app.kubernetes.io/part-of=devopsee
Annotations:            deployment.kubernetes.io/revision: 1
Selector:               app.kubernetes.io/managed-by=kustomize,app.kubernetes.io/name=workspace-operator,app.kubernetes.io/part-of=devopsee
Replicas:               1 desired | 1 updated | 1 total | 1 available | 0 unavailable
StrategyType:           RollingUpdate
MinReadySeconds:        0
RollingUpdateStrategy:  25% max unavailable, 25% max surge
Pod Template:
  Labels:           app.kubernetes.io/component=operator
                    app.kubernetes.io/managed-by=kustomize
                    app.kubernetes.io/name=workspace-operator
                    app.kubernetes.io/part-of=devopsee
  Service Account:  workspace-operator
  Containers:
   operator:
    Image:       devopsee/workspace-operator:latest
    Ports:       8080/TCP, 8081/TCP
    Host Ports:  0/TCP, 0/TCP
    Args:
      --metrics-bind-address=:8080
      --health-probe-bind-address=:8081
      --leader-elect=false
    Limits:
      cpu:     500m
      memory:  256Mi
    Requests:
      cpu:         100m
      memory:      64Mi
    Liveness:      http-get http://:8081/healthz delay=15s timeout=1s period=20s #success=1 #failure=3
    Readiness:     http-get http://:8081/readyz delay=5s timeout=1s period=10s #success=1 #failure=3
    Environment:   <none>
    Mounts:        <none>
  Volumes:         <none>
  Node-Selectors:  <none>
  Tolerations:     op=Exists
Conditions:
  Type           Status  Reason
  ----           ------  ------
  Available      True    MinimumReplicasAvailable
  Progressing    True    NewReplicaSetAvailable
OldReplicaSets:  <none>
NewReplicaSet:   workspace-operator-678bb757f7 (1/1 replicas created)
Events:
  Type    Reason             Age    From                   Message
  ----    ------             ----   ----                   -------
  Normal  ScalingReplicaSet  6m43s  deployment-controller  Scaled up replica set workspace-operator-678bb757f7 from 0 to 1
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

#### Testing

---

Now first test with → by creating a sample Custom Resource by ourself → manually - by running cli command

- 
- We will create a Node.js Environment & see

```bash
# Create a Node.js workspace using our CRD
kubectl apply -f k8s/operator/samples/workspace-nodejs.yaml
```

Ouput

```bash
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl apply -f k8s/operator/samples/workspace-nodejs.yaml
workspace.devopsee.io/my-nodejs-project created
```

- Verfiy Custom Resource creation:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ws -n devopsee-workspaces
NAME                TEMPLATE   PHASE     URL                                            AGE
my-nodejs-project   nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io   4m25s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Verify - if Operator ( Controller) as → created Pods, Services, Ingress for this Custom Resource or not.

```bash
# Watch it get created
kubectl get ws -n devopsee-workspaces -w
```

Ouput:

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ws -n devopsee-workspaces -w
NAME                TEMPLATE   PHASE     URL                                            AGE
my-nodejs-project   nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io   8s
my-nodejs-project   nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io   15s
my-nodejs-project   nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io   58s
```

- Lets what are the thing is created →

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get all -n devopsee-workspaces
NAME                    READY   STATUS    RESTARTS   AGE
pod/my-nodejs-project   1/1     Running   0          3m16s

NAME                            TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc   ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   3m16s

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods,svc,ingress -n devopsee-workspaces
NAME                    READY   STATUS    RESTARTS   AGE
pod/my-nodejs-project   1/1     Running   0          4m4s

NAME                            TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc   ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   4m4s

NAME                                              CLASS   HOSTS                                   ADDRESS        PORTS   AGE
ingress.networking.k8s.io/my-nodejs-project-ing   nginx   ws-my-nodejs-project.127.0.0.1.nip.io   192.168.49.2   80      4m3s
```

- I am able to see it in the browser:

![image.png](My%20Steps%20-%20Running%20the%20Project/image.png)

![image.png](My%20Steps%20-%20Running%20the%20Project/image%201.png)

---

- Running Express Server:
- 

![image.png](My%20Steps%20-%20Running%20the%20Project/image%202.png)

![image.png](My%20Steps%20-%20Running%20the%20Project/image%203.png)

![image.png](My%20Steps%20-%20Running%20the%20Project/image%204.png)

- Running it via Nodemon.

---

- Now Test from API

![image.png](My%20Steps%20-%20Running%20the%20Project/image%205.png)

![image.png](My%20Steps%20-%20Running%20the%20Project/image%206.png)

- Checking if the Controller has created Pod, Service, Ingress for this or not

```python
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods,svc,ingress -n devopsee-workspaces
NAME                          READY   STATUS    RESTARTS      AGE
pod/my-nodejs-project         1/1     Running   1 (13m ago)   24m
pod/ws-2a12c602-second-temp   0/1     Running   0             12s

NAME                                  TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc         ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   24m
service/ws-2a12c602-second-temp-svc   ClusterIP   10.103.131.88   <none>        80/TCP,3000/TCP   12s

NAME                                                    CLASS   HOSTS                                         ADDRESS        PORTS   AGE
ingress.networking.k8s.io/my-nodejs-project-ing         nginx   ws-my-nodejs-project.127.0.0.1.nip.io         192.168.49.2   80      24m
ingress.networking.k8s.io/ws-2a12c602-second-temp-ing   nginx   ws-ws-2a12c602-second-temp.127.0.0.1.nip.io                  80      12s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods -n devopsee-workspaces
NAME                      READY   STATUS    RESTARTS      AGE
my-nodejs-project         1/1     Running   1 (14m ago)   24m
ws-2a12c602-second-temp   1/1     Running   0             32s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ws -n devopsee-workspaces
NAME                      TEMPLATE   PHASE     URL                                                  AGE
my-nodejs-project         nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io         24m
ws-2a12c602-second-temp   python     Running   http://ws-ws-2a12c602-second-temp.127.0.0.1.nip.io   64s
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>

```

- Checking in the Browser

![image.png](My%20Steps%20-%20Running%20the%20Project/image%206.png)

---

- Now lets check → if the Custom Resource & all its things ( Pods, Services, Ingress ) - get deleted or not → if I delete My Workspace from → API

- First lets see if everything is there & running

```json
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ws -n devopsee-workspaces
NAME                      TEMPLATE   PHASE     URL                                                  AGE
my-nodejs-project         nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io         72m
ws-2a12c602-second-temp   python     Running   http://ws-ws-2a12c602-second-temp.127.0.0.1.nip.io   48m

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods,svc,ingress -n devopsee-workspaces
NAME                          READY   STATUS    RESTARTS      AGE
pod/my-nodejs-project         1/1     Running   1 (61m ago)   72m
pod/ws-2a12c602-second-temp   1/1     Running   0             48m

NAME                                  TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc         ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   72m
service/ws-2a12c602-second-temp-svc   ClusterIP   10.103.131.88   <none>        80/TCP,3000/TCP   48m

NAME                                                    CLASS   HOSTS                                         ADDRESS        PORTS   AGE
ingress.networking.k8s.io/my-nodejs-project-ing         nginx   ws-my-nodejs-project.127.0.0.1.nip.io         192.168.49.2   80      72m
ingress.networking.k8s.io/ws-2a12c602-second-temp-ing   nginx   ws-ws-2a12c602-second-temp.127.0.0.1.nip.io   192.168.49.2   80      48m

PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get all -n devopsee-workspaces
NAME                          READY   STATUS    RESTARTS      AGE
pod/my-nodejs-project         1/1     Running   1 (62m ago)   72m
pod/ws-2a12c602-second-temp   1/1     Running   0             48m

NAME                                  TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc         ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   72m
service/ws-2a12c602-second-temp-svc   ClusterIP   10.103.131.88   <none>        80/TCP,3000/TCP   48m
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>
```

- Now I Deleted the Workspace from Postman:

![image.png](My%20Steps%20-%20Running%20the%20Project/image%207.png)

```json
curl --location --request DELETE 'http://localhost:8081/api/v1/workspaces/2a12c602-6bc5-466e-9810-20edebc71306' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNWYzNzI4MTEtODk0My00NjFhLWEzMjUtZDY1YzM5OTE0MWVkIiwiZW1haWwiOiJ1c2VyQGV4YW1wbGUuY29tIiwicm9sZSI6InVzZXIiLCJpc3MiOiJkZXZvcHNlZS1hcGkiLCJzdWIiOiI1ZjM3MjgxMS04OTQzLTQ2MWEtYTMyNS1kNjVjMzk5MTQxZWQiLCJleHAiOjE3NzgwNjU0ODEsIm5iZiI6MTc3ODA2NDU4MSwiaWF0IjoxNzc4MDY0NTgxLCJqdGkiOiJiNjMwNGYwOC03MzJhLTQ2OWUtYjcxNy1lOGYzYWRhNzQ3MzEifQ.oS8G17zmlulbwUzMsdGZHappEVbciyGevT5yWihXdyc' \
--data ''
```

Output:

```json
{
    "success": true,
    "message": "Workspace deleted successfully"
}
```

---

- Lets check if that CR is still there or got deleted & all it items:

```json
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get all -n devopsee-workspaces
NAME                          READY   STATUS    RESTARTS       AGE
pod/my-nodejs-project         1/1     Running   2 (115s ago)   76m
pod/ws-2a12c602-second-temp   1/1     Running   0              52m

NAME                                  TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc         ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   76m
service/ws-2a12c602-second-temp-svc   ClusterIP   10.103.131.88   <none>        80/TCP,3000/TCP   52m
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get ws -n devopsee-workspaces
NAME                      TEMPLATE   PHASE     URL                                                  AGE
my-nodejs-project         nodejs     Running   http://ws-my-nodejs-project.127.0.0.1.nip.io         76m
ws-2a12c602-second-temp   python     Running   http://ws-ws-2a12c602-second-temp.127.0.0.1.nip.io   52m
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE> kubectl get pods,svc,ingress -n devopsee-workspaces
NAME                          READY   STATUS    RESTARTS        AGE
pod/my-nodejs-project         1/1     Running   2 (2m26s ago)   76m
pod/ws-2a12c602-second-temp   1/1     Running   0               52m

NAME                                  TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)           AGE
service/my-nodejs-project-svc         ClusterIP   10.108.11.189   <none>        80/TCP,3000/TCP   76m
service/ws-2a12c602-second-temp-svc   ClusterIP   10.103.131.88   <none>        80/TCP,3000/TCP   52m

NAME                                                    CLASS   HOSTS                                         ADDRESS        PORTS   AGE
ingress.networking.k8s.io/my-nodejs-project-ing         nginx   ws-my-nodejs-project.127.0.0.1.nip.io         192.168.49.2   80      76m
ingress.networking.k8s.io/ws-2a12c602-second-temp-ing   nginx   ws-ws-2a12c602-second-temp.127.0.0.1.nip.io   192.168.49.2   80      52m
PS C:\Users\PrajwalRaj\Desktop\DevOpsee Proje\Cloud IDE>

```

- Turns out they are still there.