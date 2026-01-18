# ---------- builder: compile Go app ----------
FROM golang:1.25.5-bookworm AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Pick ONE of these, depending on which folder has your main package:
#RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
 #   go build -trimpath -ldflags="-s -w" -o /out/terraform_validator ./hcl1_check
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/terraform_validator ./golang-terraform-updater

# ---------- runtime: ubuntu + terraform0.11 + your binary ----------
FROM ubuntu:22.04 AS runtime

ARG DEBIAN_FRONTEND=noninteractive
ARG TF011_VERSION=0.11.15
ARG TF_ZIP=terraform_${TF011_VERSION}_linux_amd64.zip

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates \
      curl \
      unzip \
      nano \
    && rm -rf /var/lib/apt/lists/*

# Install terraform 0.11 as terraform0.11
RUN set -eux; \
    curl -fsSL -o /tmp/${TF_ZIP} \
      https://releases.hashicorp.com/terraform/${TF011_VERSION}/${TF_ZIP}; \
    unzip /tmp/${TF_ZIP} -d /tmp/; \
    mv /tmp/terraform /usr/local/bin/terraform0.11; \
    chmod +x /usr/local/bin/terraform0.11; \
    rm -f /tmp/${TF_ZIP}

COPY --from=builder /out/terraform_validator /usr/local/bin/terraform_validator

WORKDIR /work
COPY ./cloudops cloudops


# ---------- normal entrypoint ----------
ENTRYPOINT ["terraform_validator"]

# ---------- DEBUG ENTRYPOINT ----------
# Uncomment this line to keep the container running forever for debugging:
# ENTRYPOINT ["sh", "-c", "echo 'Debug mode: sleeping forever' && tail -f /dev/null"]