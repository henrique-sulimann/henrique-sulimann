<picture>
  <source media="(min-width: 601px) and (prefers-color-scheme: dark)" srcset="assets/hero-dark.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/hero-narrow-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/hero-narrow-light.svg">
  <img alt="Henrique Sulimann, DevOps Engineer Specialist. An isometric hub and spoke on Google Cloud: GitHub Actions and Terraform feed Argo CD, which delivers to GKE and observability." src="assets/hero-light.svg" width="100%">
</picture>

At **The PAC Group** I architect the company's platform on Google Cloud, from the network underneath to the pipeline on top. I like infrastructure that is efficient, scalable and secure, and I like it written as code.

- **Cloud:** a hub-and-spoke architecture on Google Cloud, with microservices on GKE and frontends served from Cloud Storage through a load balancer and CDN.
- **Infrastructure as code:** a Terraform monorepo with its own modules, applied by Atlantis from the pull request.
- **Delivery:** Helm charts, Argo CD and custom GitHub Actions. An app's databases, Redis and queues ship from the same repository and pipeline as its code, through Config Connector.
- **Observability:** dashboards, alerts, metrics and traces with OpenTelemetry and Google Cloud, plus Sentry on the frontends.

## How a change reaches Google Cloud

<picture>
  <source media="(min-width: 601px) and (prefers-color-scheme: dark)" srcset="assets/delivery-dark.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/delivery-narrow-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/delivery-narrow-light.svg">
  <img alt="Services go through GitHub Actions and Argo CD to GKE. App infrastructure goes through GitHub Actions, Argo CD and Config Connector to databases, Redis and queues. Frontends go through GitHub Actions to a bucket behind a CDN. Terraform foundations are applied by Atlantis. OpenTelemetry, Google Cloud Observability and Sentry watch all of it." src="assets/delivery-light.svg" width="100%">
</picture>

## Activity

<picture>
  <source media="(min-width: 601px) and (prefers-color-scheme: dark)" srcset="assets/activity-dark.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/activity-narrow-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/activity-narrow-light.svg">
  <img alt="GitHub activity over the last 12 months: total contributions, a bar for each week, active days, longest streak and main languages of the public repositories." src="assets/activity-light.svg" width="100%">
</picture>

## Toolbox

| | Day to day | Also worked with |
|---|---|---|
| **Cloud** | Google Cloud | AWS, Azure |
| **Containers** | Kubernetes, GKE, Helm, Argo CD, Docker | Kustomize |
| **Infrastructure as code** | Terraform, Atlantis, Config Connector | Ansible, SaltStack |
| **CI/CD** | GitHub Actions | GitLab CI, Azure DevOps |
| **Observability** | OpenTelemetry, Google Cloud Observability, Sentry | Prometheus, Grafana, Datadog, New Relic, ELK, Zabbix |
| **Languages** | Go, Python, TypeScript, Shell | PowerShell |
| **Data and messaging** | PostgreSQL, Redis, Pub/Sub | MySQL, MongoDB, DynamoDB, Kafka, RabbitMQ, SQS, SNS |
| **Platform services** | Cloud DNS, Secret Manager | Vault, Consul, AWS Lambda, Cloud Run |

## Public code

- [crossplane-aws-frontend-composition](https://github.com/henrique-sulimann/crossplane-aws-frontend-composition): a Crossplane function in Go that turns one YAML resource into a static frontend on AWS, with a locked-down S3 bucket behind CloudFront.
- [golang-restapi-clean-architecture](https://github.com/henrique-sulimann/golang-restapi-clean-architecture): a REST API in Go, organized with clean architecture.
- [eks_cluster_fargate](https://github.com/henrique-sulimann/eks_cluster_fargate): an EKS cluster on Fargate with its VPC and external-dns, in Terraform.

<sub>No widgets here: a small Go program draws every image on this page, and GitHub Actions redraws them daily. <a href="docs/README.md">See how it works</a>.</sub>
