FROM gcr.io/distroless/static
WORKDIR /app
COPY app /app/app
EXPOSE 8080
CMD ["/app/app"]
