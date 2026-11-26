FROM golang:1.24-bookworm AS cli
WORKDIR /src
COPY exam-cli/go.mod exam-cli/go.sum ./
RUN go mod download
COPY exam-cli/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /exam-cli .

FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && \
    apt-get install -y --no-install-recommends bash coreutils procps iproute2 curl ca-certificates vim nano less grep sed gawk findutils tar gzip unzip nginx python3 supervisor sudo && \
    rm -rf /var/lib/apt/lists/* && \
    useradd -m -s /bin/bash exam && \
    mkdir -p /etc/exam /opt/exam /var/log/exam /var/lib/exam
COPY images/advanced/init.sh /opt/exam/init.sh
COPY images/advanced/generator.py /opt/exam/generator.py
COPY images/advanced/services/ /opt/exam/services/
COPY images/advanced/stages/ /opt/exam/stages/
COPY images/advanced/supervisord.conf /etc/supervisor/conf.d/exam.conf
COPY images/advanced/sudoers /etc/sudoers.d/exam
COPY --from=cli /exam-cli /usr/local/bin/exam-cli
RUN chmod 0440 /etc/sudoers.d/exam && chmod 0755 /opt/exam/init.sh /opt/exam/generator.py /usr/local/bin/exam-cli
USER root
ENTRYPOINT ["/bin/bash", "/opt/exam/init.sh"]