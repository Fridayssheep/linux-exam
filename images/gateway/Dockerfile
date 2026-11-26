FROM golang:1.24-bookworm AS builder
WORKDIR /src
COPY exam-gateway/go.mod exam-gateway/go.sum* ./
RUN go mod download
COPY exam-gateway/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /exam-gateway .

FROM debian:bookworm-slim
RUN apt-get update && \
    apt-get install -y --no-install-recommends openssh-server sudo ca-certificates docker.io && \
    rm -rf /var/lib/apt/lists/* && \
    useradd -m -s /bin/bash exam && mkdir -p /run/sshd /etc/exam
COPY images/gateway/sshd_config /etc/ssh/sshd_config
COPY images/gateway/sudoers /etc/sudoers.d/exam-gateway
COPY images/gateway/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY --from=builder /exam-gateway /usr/local/bin/exam-gateway
RUN chmod 0440 /etc/sudoers.d/exam-gateway && chmod 0755 /usr/local/bin/entrypoint.sh /usr/local/bin/exam-gateway
EXPOSE 22
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]