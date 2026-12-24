# Package mirror overrides for internal builds. `docker build .` without arguments is unchanged.
#   docker build --build-arg APK_REPO=https://mirror.example.com/alpine \
#                --build-arg PIP_INDEX_URL=https://mirror.example.com/api/pypi/group/simple .
FROM telegraf:1.40-alpine

ARG APK_REPO=""
ARG PIP_INDEX_URL=https://pypi.org/simple

ENV ZOOKEEPER_MONITORING_HOME=/opt/zookeeper-monitoring \
    MONITORING_LOGS=/tmp/monitoring/logs

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

RUN mkdir -p ${ZOOKEEPER_MONITORING_HOME}

COPY docker/config/requirements.txt ${ZOOKEEPER_MONITORING_HOME}/requirements.txt
COPY exec-scripts/ ${ZOOKEEPER_MONITORING_HOME}/exec-scripts/
COPY docker/docker-entrypoint.sh /docker-entrypoint.sh

# Install misc. tools
RUN set -x \
    && apk add --upgrade --no-cache bash curl tini python3 apk-tools openssl \
       net-snmp-tools net-snmp-agent-libs net-snmp-libs

RUN rm -f /usr/lib/python3*/EXTERNALLY-MANAGED

RUN  python3 -m ensurepip \
    && rm -r /usr/lib/python*/ensurepip \
    && pip3 install --no-cache-dir --upgrade pip==26.2.1 \
    && pip3 install --no-cache-dir setuptools==84.0.0 \
    && pip3 install -r ${ZOOKEEPER_MONITORING_HOME}/requirements.txt \
    && chmod -R 777 ${ZOOKEEPER_MONITORING_HOME}/exec-scripts \
    && chmod +x /docker-entrypoint.sh \
    && python3 -m unittest discover -s ${ZOOKEEPER_MONITORING_HOME}/exec-scripts -p "test_*.py" \
    && rm -fr ${ZOOKEEPER_MONITORING_HOME}/exec-scripts/test_*.py \
    && rm -rf /var/cache/apk/*

# Upgrade all tools to avoid vulnerabilities
RUN set -x && apk upgrade --available

# Upgrade tools from edge to avoid vulnerabilities
RUN apk add --update --no-cache --upgrade \
        pcre2 curl gnutls libcurl jq

USER 1000:0
WORKDIR ${ZOOKEEPER_MONITORING_HOME}

ENTRYPOINT ["/docker-entrypoint.sh"]
