FROM ghcr.io/astral-sh/uv:python3.12-trixie-slim

WORKDIR /app
RUN apt update \
    && apt install -y --upgrade --no-install-recommends \
    git=1:2.47.3-0+deb13u1 \
    curl=8.14.1-2+deb13u2 \
    build-essential \
    cmake \
    python3-dev \
    && apt clean \
    && rm -rf /var/lib/apt/lists/*

RUN git clone https://github.com/Aratako/MioTTS-Inference
RUN cd MioTTS-Inference && uv sync

RUN curl -fsSL https://lmstudio.ai/install.sh | bash

ENV PATH="/root/.lmstudio/bin:$PATH"
COPY startup.sh /app/scripts/startup.sh
RUN chmod +x /app/scripts/startup.sh

EXPOSE 8001
ENTRYPOINT ["/app/scripts/startup.sh"]