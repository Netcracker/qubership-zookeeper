FROM --platform=$BUILDPLATFORM golang:1.27-alpine3.24 as builder
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH

WORKDIR /workspace
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the go source
COPY main.go main.go

# Tests
#RUN CGO_ENABLED=0 go test -v ./...
# Build
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} GO111MODULE=on go build -a -o zookeeper-assistant main.go

FROM eclipse-temurin:21-jdk-alpine-3.24

ENV ZOOKEEPER_HOME=/opt/zookeeper \
    ZOOKEEPER_OPT=/var/opt/zookeeper \
    ZOOKEEPER_DATA=/var/opt/zookeeper/data \
    ZOOKEEPER_BACKUP_SOURCE_DIR=/var/opt/zookeeper/data/version-2 \
    ZOOKEEPER_BACKUP_DESTINATION_DIR=/opt/zookeeper/backup-storage/tmp \
    ZOOKEEPER_RECOVERY_DIR=/opt/zookeeper/backup-storage/recover \
    ZOOKEEPER_CLIENT_PORT=2181 \
    ZOOKEEPER_FOLLOWERS_PORT=2888 \
    ZOOKEEPER_ELECTION_PORT=3888 \
    ZOOKEEPER_BACKUP_PORT=8081

WORKDIR /
COPY --from=builder --chown=${USER_UID} /workspace/zookeeper-assistant .

# Install misc tools
RUN set -x \
    && apk add --update --no-cache \
        bash \
        shadow \
        netcat-openbsd \
        jq \
        tini \
        rsync \
        curl \
        grep \
        ca-certificates \
        wget \
        jattach \
        iputils \
        findutils \
        util-linux \
        apk-tools \
        ncdu \
        coreutils \
        openssl \
        procps \
        zip \
    && rm -rf /var/cache/apk/*

# Add unpriviliged user
RUN set -x \
    && groupadd -r zookeeper --gid=1000 \
    && useradd -s /bin/bash -r -g zookeeper --uid=1000 zookeeper \
    && usermod -a -G 0 zookeeper

# Reminder: we don't upgrade it to 3.9.x until Clickhouse support
ARG DISTRO_NAME=apache-zookeeper-3.8.8-bin
ARG DISTRO_VERSION_NAME=zookeeper-3.8.8
# Download Apache Zookeeper and install
RUN set -x \
    && export DISTR_DIR="$(mktemp -d)" \
	  && wget \
        --no-check-certificate \
        -nv \
        -O ${DISTR_DIR}/${DISTRO_NAME}.tar.gz \
        "https://archive.apache.org/dist/zookeeper/${DISTRO_VERSION_NAME}/${DISTRO_NAME}.tar.gz" \
    && tar -xf ${DISTR_DIR}/${DISTRO_NAME}.tar.gz -C ${DISTR_DIR} \
    && mkdir -p ${ZOOKEEPER_HOME} \
    && mv ${DISTR_DIR}/${DISTRO_NAME}/* ${ZOOKEEPER_HOME} \
    && rm -rf ${DISTR_DIR} \
    && mkdir -p ${ZOOKEEPER_OPT} \
    && mkdir -p ${ZOOKEEPER_DATA}

ARG JOLOKIA_VERSION="1.7.3"
# Download Jolokia
RUN set -x \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/jolokia-jvm-${JOLOKIA_VERSION}.jar \
        "https://repo1.maven.org/maven2/org/jolokia/jolokia-jvm/${JOLOKIA_VERSION}/jolokia-jvm-${JOLOKIA_VERSION}.jar"

ARG PROMETHEUS_JMX_EXPORTER_VERSION="1.1.0"
# Download jmx_prometheus_javaagent
RUN set -x \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/jmx_prometheus_javaagent-${PROMETHEUS_JMX_EXPORTER_VERSION}.jar \
        "https://github.com/prometheus/jmx_exporter/releases/download/${PROMETHEUS_JMX_EXPORTER_VERSION}/jmx_prometheus_javaagent-${PROMETHEUS_JMX_EXPORTER_VERSION}.jar"

ARG TMP_DIR="/tmp"
## Download and install async-profiler
RUN set -x \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${TMP_DIR}/async-profiler-3.0-linux-x64.tar.gz \
        "https://github.com/async-profiler/async-profiler/releases/download/v3.0/async-profiler-3.0-linux-x64.tar.gz" \
    && tar -xzf /tmp/async-profiler-3.0-linux-x64.tar.gz -C /opt/ \
    && ln -s /opt/async-profiler-3.0-linux-x64/profiler.sh /usr/local/bin/profiler \
    && rm -f ${TMP_DIR}/async-profiler-3.0-linux-x64.tar.gz

ARG NETTY_VERSION="4.1.139.Final"
RUN set -x \
    && rm -f ${ZOOKEEPER_HOME}/lib/netty-*-4.1.138.Final.jar \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-buffer-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-buffer/${NETTY_VERSION}/netty-buffer-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-codec-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-codec/${NETTY_VERSION}/netty-codec-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-common-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-common/${NETTY_VERSION}/netty-common-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-handler-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-handler/${NETTY_VERSION}/netty-handler-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-resolver-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-resolver/${NETTY_VERSION}/netty-resolver-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-transport-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-transport/${NETTY_VERSION}/netty-transport-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-transport-classes-epoll-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-transport-classes-epoll/${NETTY_VERSION}/netty-transport-classes-epoll-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-transport-native-epoll-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-transport-native-epoll/${NETTY_VERSION}/netty-transport-native-epoll-${NETTY_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/netty-transport-native-unix-common-${NETTY_VERSION}.jar \
        "https://repo1.maven.org/maven2/io/netty/netty-transport-native-unix-common/${NETTY_VERSION}/netty-transport-native-unix-common-${NETTY_VERSION}.jar"

ARG LOGBACK_VERSION="1.3.16"
# Replace logback 1.3.15 bundled with ZooKeeper 3.8.8 (CVE-2025-11226)
RUN set -x \
    && rm -f ${ZOOKEEPER_HOME}/lib/logback-classic-1.3.15.jar ${ZOOKEEPER_HOME}/lib/logback-core-1.3.15.jar \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/logback-classic-${LOGBACK_VERSION}.jar \
        "https://repo1.maven.org/maven2/ch/qos/logback/logback-classic/${LOGBACK_VERSION}/logback-classic-${LOGBACK_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/logback-core-${LOGBACK_VERSION}.jar \
        "https://repo1.maven.org/maven2/ch/qos/logback/logback-core/${LOGBACK_VERSION}/logback-core-${LOGBACK_VERSION}.jar"

ARG JACKSON_VERSION="2.22.4"
# Replace jackson-databind 2.22.3 bundled with ZooKeeper 3.8.8 (CVE-2026-110879)
RUN set -x \
    && rm -f ${ZOOKEEPER_HOME}/lib/jackson-databind-2.22.3.jar ${ZOOKEEPER_HOME}/lib/jackson-core-2.22.3.jar \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/jackson-databind-${JACKSON_VERSION}.jar \
        "https://repo1.maven.org/maven2/com/fasterxml/jackson/core/jackson-databind/${JACKSON_VERSION}/jackson-databind-${JACKSON_VERSION}.jar" \
    && wget \
        --no-check-certificate \
        -nv \
        -O ${ZOOKEEPER_HOME}/lib/jackson-core-${JACKSON_VERSION}.jar \
        "https://repo1.maven.org/maven2/com/fasterxml/jackson/core/jackson-core/${JACKSON_VERSION}/jackson-core-${JACKSON_VERSION}.jar"

COPY docker/config/ ${ZOOKEEPER_HOME}/conf/
COPY docker/docker-entrypoint.sh /
COPY docker/zkHealth.sh ${ZOOKEEPER_HOME}/bin
COPY docker/dr_reconfig.sh ${ZOOKEEPER_HOME}/bin

# Adapt grants
RUN chgrp -R 0 ${ZOOKEEPER_HOME} \
    && chgrp -R 0 ${ZOOKEEPER_OPT} \
    && chmod -R g+rw ${ZOOKEEPER_HOME} \
    && chmod -R g+rw ${ZOOKEEPER_OPT} \
    && find ${ZOOKEEPER_HOME} -type d -exec chmod g+x {} + \
    && find ${ZOOKEEPER_OPT} -type d -exec chmod g+x {} + \
    && chmod +x ${ZOOKEEPER_HOME}/bin/*.sh \
    && chmod +x /docker-entrypoint.sh

# Upgrade all tools to avoid vulnerabilities
RUN set -x && apk upgrade --available

# Upgrade tools from edge to avoid vulnerabilities
RUN  apk add --update --no-cache --upgrade \
        pcre2 curl gnutls libcurl jq musl-utils binutils libpng libcap2

USER 1000:0
WORKDIR ${ZOOKEEPER_HOME}

# Expose the ports and set up volumes for the data directory
EXPOSE ${ZOOKEEPER_CLIENT_PORT} ${ZOOKEEPER_FOLLOWERS_PORT} ${ZOOKEEPER_ELECTION_PORT} ${ZOOKEEPER_BACKUP_PORT}
VOLUME ["${ZOOKEEPER_DATA}"]

ENTRYPOINT ["/sbin/tini" ,"--", "/docker-entrypoint.sh"]
CMD ["start"]
