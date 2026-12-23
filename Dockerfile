FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod main.go ./
COPY mock ./mock
RUN CGO_ENABLED=0 go build -o /mockdock .
FROM scratch
COPY --from=build /mockdock /mockdock
COPY example.json /example.json
USER 65532
ENTRYPOINT ["/mockdock","-listen","0.0.0.0:8080"]
