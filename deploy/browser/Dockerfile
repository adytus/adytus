FROM python:3.12-slim-bookworm AS gateway
RUN pip install --no-cache-dir aiohttp==3.14.5 \
    && useradd --create-home --uid 10001 browser
WORKDIR /app
COPY common.py gateway.py ./
USER browser
CMD ["python", "gateway.py"]

FROM gateway AS browser
USER root
RUN pip install --no-cache-dir camoufox==0.5.9 \
    && python -m playwright install-deps firefox \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /usr/local/lib/python3.12/site-packages/fpgen/data \
    && chown -R browser:browser /usr/local/lib/python3.12/site-packages/fpgen
COPY renderer.py ./
USER browser
RUN camoufox fetch
CMD ["python", "renderer.py"]
