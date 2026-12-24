FROM python:3.13-alpine
WORKDIR /app
COPY --chmod=644 app.py index.html ./
USER 65534:65534
EXPOSE 8080
CMD ["python","-B","-u","app.py"]
