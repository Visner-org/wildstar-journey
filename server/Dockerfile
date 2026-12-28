FROM python:3.13-alpine
ENV PYTHONUNBUFFERED=1 PYTHONDONTWRITEBYTECODE=1 JOURNEY_LISTEN=0.0.0.0 JOURNEY_DATA_DIR=/data
RUN adduser -D -H -u 10001 journey && mkdir /data && chown journey /data
WORKDIR /app
COPY LICENSE ./
COPY licenses ./licenses
COPY server/*.py ./
USER journey
VOLUME /data
EXPOSE 5087
HEALTHCHECK --interval=60s --timeout=5s --start-period=10s --start-interval=1s \
  CMD ["python3", "-c", "import urllib.request as u; u.urlopen('http://127.0.0.1:5087/health', timeout=4)"]
CMD ["python3", "journey.py"]
