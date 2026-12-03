#!/usr/bin/env bash
# Construye y sube las 4 imágenes a ECR desde tu computadora.
# Uso: AWS_ACCOUNT_ID=123456789012 AWS_REGION=us-east-1 ./aws/push-ecr.sh
set -euo pipefail
: "${AWS_ACCOUNT_ID:?Define AWS_ACCOUNT_ID}"
REGION="${AWS_REGION:-us-east-1}"
TAG="${IMAGE_TAG:-v1}"
REGISTRY="$AWS_ACCOUNT_ID.dkr.ecr.$REGION.amazonaws.com"

aws ecr get-login-password --region "$REGION" | docker login --username AWS --password-stdin "$REGISTRY"
for svc in users auth orders products; do
  docker build -t "$REGISTRY/$svc-api:$TAG" "./$svc-api"
  docker push "$REGISTRY/$svc-api:$TAG"
done
aws ecr describe-images --region "$REGION" --repository-name users-api --query 'imageDetails[].imageTags'
