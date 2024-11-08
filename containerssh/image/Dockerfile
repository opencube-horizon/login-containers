FROM alpine
RUN apk upgrade --no-cache && apk add --no-cache 'libssl3' 'libcrypto3'
RUN adduser --uid 1022 --disabled-password --system --no-create-home containerssh

USER 1022:1022
COPY containerssh /

USER 0:0
RUN chmod +x /containerssh
ENTRYPOINT ["/containerssh"]
CMD ["--config", "/etc/containerssh/config.yaml"]
VOLUME /etc/containerssh
VOLUME /var/secrets

# Run as user 1022 to avoid running as root
USER 1022:1022
# Expose SSH port
EXPOSE 2222
# Expose metrics port (disabled by default)
EXPOSE 9100