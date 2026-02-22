#!/bin/bash

set -euo pipefail

lms get "https://huggingface.co/Aratako/MioTTS-GGUF/resolve/main/MioTTS-0.1B-Q8_0.gguf"
lms load miotts
lms server start
cd /app/MioTTS-Inference
uv run python run_server.py --llm-base-url http://localhost:1234/v1