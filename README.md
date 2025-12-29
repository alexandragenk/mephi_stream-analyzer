# Stream Analyzer

**High-load Go service with streaming analytics (rolling average & anomaly detection) deployed in Kubernetes (Minikube)**

---

## О проекте

**Stream Analyzer** — учебный high-load сервис на Go для приёма потоковых метрик  
(симуляция IoT / API-нагрузки) и расчёта базовой аналитики без использования ML.

Проект сделан с упором на:
- асинхронную обработку событий,
- устойчивость под нагрузкой,
- корректное развёртывание в Kubernetes,
- observability (метрики + автоскейлинг).

---

## Ключевые особенности

### Кольцевой буфер (ring buffer)

В основе аналитики используется **кольцевой буфер фиксированного размера (50 событий)**:

- хранит только последние N значений `rps`
- не растёт в памяти со временем
- обеспечивает **O(1)** добавление и пересчёт
- идеально подходит для streaming-сценариев

На основе данных в буфере считаются:
- `rolling_avg` — скользящее среднее
- `stddev` — стандартное отклонение
- `z_score` — отклонение последнего значения
- `anomaly` — флаг аномалии (`|z| > 2`)

---

## Стек технологий

- **Go 1.24+**
- **Redis** (хранение состояния и последних событий)
- **Docker**
- **Kubernetes (Minikube)**
- **Helm**
- **NGINX Ingress Controller**
- **Prometheus**
- **HPA (CPU based)**
- **k6 для нагрузочного тестирования**

---

## Архитектура

```
Client / Load test
        |
     Ingress
        |
   Stream Analyzer (Pods)
        |
      Redis (cache)
        |
   Prometheus
        |
    Grafana
```

---

## HTTP API

### GET /health

Проверка состояния сервиса (liveness / readiness).

Ответ:
`ok`

---

### POST /ingest

Приём потоковых метрик.

```json
{
  "ts": 1735516800,
  "device": "device-1",
  "cpu": 0.25,
  "rps": 120
}
```

Валидация:
- `ts > 0`
- `device` не пустой
- `cpu >= 0`
- `rps >= 0`

Поведение:
- событие сохраняется в Redis (`last:<device>`, TTL 10 минут)
- событие отправляется в **buffered channel**
- при переполнении буфера событие дропается (backpressure без блокировки)

---

### GET /analyze

Возвращает текущий снапшот аналитики.

```json
{
  "count": 10234,
  "last_rps": 120,
  "rolling_avg": 98.3,
  "stddev": 5.1,
  "z_score": 0.42,
  "anomaly": false
}
```

---

### GET /metrics

Метрики Prometheus:
- ingest_requests_total
- ingest_bad_requests_total
- events_dropped_total
- analytics_rolling_avg_rps
- analytics_zscore_rps

---

## Docker и Docker Hub

Образ сервиса собирается через Docker и опубликован в **Docker Hub**.

### Сборка образа

```bash
docker build -t akalashnikova7/stream-analyzer:0.1.0 .
```

Dockerfile — multi-stage:
- builder: `golang:1.24-alpine`
- runtime: `gcr.io/distroless/base-debian12`

### Публикация в Docker Hub

```bash
docker push akalashnikova7/stream-analyzer:0.1.0
```

### Использование образа в Helm

В values/параметрах релиза указывается репозиторий и тег:

```yaml
image:
  repository: akalashnikova7/stream-analyzer
  tag: "0.1.0"
```
---

## Развёртывание в Kubernetes (Minikube)

### Требования

- Docker
- kubectl
- helm
- minikube

и аддоны:
- minikube addons enable metrics-server
- minikube addons enable ingress

```
minikube start --cpus=4 --memory=6g
minikube addons enable ingress
minikube addons enable metrics-server
kubectl get pods -n kube-system | grep -E "ingress|metrics"
```
---

## Helm-шаблонизация и конфигурация

Проект использует **Helm templates** для параметризации и переиспользуемого развёртывания сервиса
в Kubernetes без хардкода окружений и инфраструктурных деталей.

### Что параметризовано

Через `values.yaml` и шаблоны Helm настраиваются:

- имя release и namespace
- Docker-образ (`image.repository`, `image.tag`)
- количество реплик
- HTTP-порт сервиса
- переменные окружения (адрес Redis, размер буфера)
- ресурсы pod’ов (requests / limits)
- HPA (min/max replicas, target CPU)
- Ingress (host, path)

Это позволяет:
- разворачивать сервис в разных окружениях (local / staging)
- менять конфигурацию **без пересборки образа**
- управлять поведением сервиса декларативно

### Примеры templates

Deployment, Service, Ingress и HPA описаны как Helm-шаблоны.
Значения подставляются из `values.yaml`


### Redis как dependency chart

Redis подключён как **Helm dependency**:

- используется готовый chart `bitnami/redis`
- dependency объявлена в `Chart.yaml`
- конфигурация Redis задаётся через `values.yaml`
- сервис не содержит Redis внутри себя

Такой подход:
- отражает production-практику работы с зависимостями
- упрощает замену Redis на внешний сервис
- показывает работу с Helm dependency management

---

### Установка Stream Analyzer и зависимостей
требует предварительной установки прометея из за наличия сервис монитора

```
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update

helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
  -n monitoring --create-namespace

kubectl create namespace stream-analyzer
helm dependency build deploy/stream-analyzer
helm upgrade --install stream-analyzer ./deploy/stream-analyzer \
  -n stream-analyzer
```
Установка Grafana:
1. Добавить репозиторий Grafana
```
helm repo add grafana https://grafana.github.io/helm-charts
helm repo update
```
2. Установить Grafana
```
helm upgrade --install grafana grafana/grafana \
  -n monitoring \
  --create-namespace
```

3. Получить пароль администратора
```
kubectl get secret --namespace monitoring grafana \
  -o jsonpath="{.data.admin-password}" | base64 --decode
echo
```

Логин:
```
admin
```

4. Пробросить порт и открыть Grafana и Prometheus
```
kubectl port-forward -n monitoring svc/grafana 3000:80
kubectl port-forward -n monitoring svc/kps-kube-prometheus-prometheus 9090:9090
```

Открыть в браузере:

http://localhost:3000
http://localhost:9090
---

## Ingress и /etc/hosts (обязательно)

Ingress использует hostname:

```
stream-analyzer.local
```

Получить IP Minikube:
```bash
minikube ip
```

Добавить в `/etc/hosts`:
```bash
sudo sh -c 'echo "192.168.49.2 stream-analyzer.local" >> /etc/hosts'
```

⚠️ Без этой правки сервис **не будет доступен по dns имени**,  
port-forward намеренно не используется.

---

## Автоскейлинг (HPA)

- minReplicas: 2
- maxReplicas: 5
- масштабирование по CPU

```bash
kubectl get hpa
```

---

## Нагрузочное тестирование
Команды для запуска в кластере:
```bash
k6 run -e BASE_URL=http://stream-analyzer.local loadtest/k6_500_quality.js
k6 run -e BASE_URL=http://stream-analyzer.local loadtest/k6_1000rps.js

```

Ожидаемо:
- ≥ 1000 RPS
- HPA масштабируется
- аномалии корректно детектируются

---

## Итог

Проект демонстрирует:
- реализацию streaming-аналитики без ML
- использование кольцевого буфера
- работу с Redis как зависимостью Helm-чарта
- полноценное развёртывание в Kubernetes
- базовую observability и автоскейлинг