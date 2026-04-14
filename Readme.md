# 🚀 API em Go - Exercício de CI/CD e Infraestrutura

![Go Version](https://img.shields.io/badge/Go-1.26-blue.svg)
![Docker](https://img.shields.io/badge/Docker-Enabled-blue.svg)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Ready-blue.svg)
![CI/CD](https://img.shields.io/badge/CI%2FCD-GitHub%20Actions-2088FF.svg?logo=github-actions)

## 📌 Sobre o Projeto

Este projeto é uma API desenvolvida em Go 🐹 com foco na construção, estruturação e treinamento de infraestrutura, conteinerização e um pipeline completo de **CI/CD** utilizando as melhores ferramentas do mercado. 

O sistema simula um cenário real de entrega contínua corporativa, garantindo desde a formatação e análise do código-fonte até os testes de vulnerabilidades de infraestrutura, culminando em um deploy totalmente versionado e monitorado em múltiplos ambientes.

---

## 🛠️ Tecnologias Utilizadas

- **Linguagem Core:** Go
- **Banco de Dados:** PostgreSQL 🐘
- **Gerenciador de BD:** pgAdmin 4
- **Conteinerização:** Docker & Docker Compose (Multi-stage build) 🐳
- **Deploy:** Render
- **CI/CD Engine:** GitHub Actions 🐙

---

## 🔄 Pipeline Automatizada (CI/CD)

O ciclo de vida de todo o projeto é centralizado e mantido através do GitHub Actions usando instâncias isoladas (workflows separados, como `ci`, `cd-prd`, `container`) com as seguintes responsabilidades:

### 1️⃣ Continuous Integration (CI)
Garante a integridade da aplicação antes de qualquer release.
- **Testes Unitários:** Validação automatizada das regras de negócio.
- **Code Lint:** Verificação de formatação e padronização com `golangci-lint`.
- **Qualidade Contínua:** Integração com **SonarQube** para interceptar bugs lógicos, *code smells* e atestar cobertura de testes (Quality Gate).
- **Segurança (SAST):** Monitoramento e análise estática do código usando o **Semgrep** para pegar vulnerabilidades cruciais do Go.

### 2️⃣ Build e Containerização 
Valida e gera a imagem do sistema para ser entregue aos ambientes.
- **Docker Linting:** Validação das boas práticas de escrita de container utilizando o **Hadolint**.
- **Processo Multi-stage:** Compilação otimizada em Go deixando a imagem final (runtime) super leve e performática.
- **Scan de Alta Precisão:** Inspeção minuciosa com o **Trivy** buscando vulnerabilidades conhecidas (CVEs) tanto no SO embarcado quanto nas bibliotecas da base da imagem gerada.

### 3️⃣ Continuous Deployment & DAST (CD)
- **Homologação:** O deploy ocorre em fluxo contínuo na arquitetura do Render via _Webhook_.
- **Pentest Dinâmico (DAST):** Teste de stress agressivo e de vulnerabilidade web via **OWASP ZAP** atacando ativamente o ambiente de HML.
- **Produção:** Ambientes rigorosos isolados que recebem a carga validada (Deploy PRD).

---

## 🏗️ Orquestração e Serviços (Docker Compose)

O empacotamento completo do sistema une os seguintes recursos rodando na mesma stack de rede para simplificar testes de estresse ou validações de banco:

- 🚀 **`api-go`:** Core de processamento da aplicação com a porta padrão mapeada sob o host (`3000`).
- 🐘 **`db(postgres)`:** Banco de dadose persistente mantendo todas as entidades e tabelas.
- 🗃️ **`pgadmin`:** Camada gráfica para auditoria facilitada sob banco de dados, configurada em rede fechada (`bridge`).

---
> 💡 *Nota: Repositório dedicado à experimentação de automações modernas em DevSecOps, servindo como uma base de referências arquiteturais.*