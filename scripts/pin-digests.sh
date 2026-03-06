#!/usr/bin/env bash
set -euo pipefail

# Usage: ./scripts/pin-digests.sh <builder-image> <final-image>
# Example: ./scripts/pin-digests.sh golang:1.25.5-alpine gcr.io/distroless/static-debian12

BUILDER_IMG=${1:-golang:1.25.5-alpine}
FINAL_IMG=${2:-gcr.io/distroless/static-debian12}
OUTFILE=${3:-pinned-digests.env}

echo "Pulling ${BUILDER_IMG}..."
docker pull "${BUILDER_IMG}"
builder_digest=$(docker inspect --format='{{index .RepoDigests 0}}' "${BUILDER_IMG}")

echo "Pulling ${FINAL_IMG}..."
docker pull "${FINAL_IMG}"
final_digest=$(docker inspect --format='{{index .RepoDigests 0}}' "${FINAL_IMG}")

if [[ -z "$builder_digest" || -z "$final_digest" ]]; then
  echo "Failed to resolve one or more digests. Ensure Docker is running and image names are correct." >&2
  exit 2
fi

echo "Writing ${OUTFILE}"
cat > "$OUTFILE" <<EOF
GOBUILDER_IMAGE=${builder_digest}
DISTROLESS_IMAGE=${final_digest}
EOF

echo "Wrote $OUTFILE"
echo
echo "To build with pinned images:" 
echo "docker build --build-arg GOBUILDER_IMAGE=\"\${GOBUILDER_IMAGE}\" --build-arg DISTROLESS_IMAGE=\"\${DISTROLESS_IMAGE}\" -t pilanggandu/ppob:local ." 
echo
echo "Or source the file and run the build:"
echo "  source ${OUTFILE} && docker build --build-arg GOBUILDER_IMAGE=\"${GOBUILDER_IMAGE}\" --build-arg DISTROLESS_IMAGE=\"${DISTROLESS_IMAGE}\" -t pilanggandu/ppob:local ."
