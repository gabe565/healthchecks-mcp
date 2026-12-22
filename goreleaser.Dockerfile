FROM gcr.io/distroless/static:nonroot
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/healthchecks-mcp /
ENTRYPOINT ["/healthchecks-mcp"]
