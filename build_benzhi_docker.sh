#!/bin/sh
set -eu

IMAGE_NAME="batterystore"

if [ -z "${1:-}" ]; then
  TAG="latest"
else
  TAG="$1"
fi

docker build -f benzhi.Dockerfile -t "${IMAGE_NAME}:${TAG}" .
