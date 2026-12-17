FROM python:3.12-slim
WORKDIR /app
ENV APP_VERSION=2.0
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
RUN useradd --create-home appuser && mkdir -p /data && chown appuser:appuser /data
USER appuser
EXPOSE 5000
CMD ["python", "app.py"]
