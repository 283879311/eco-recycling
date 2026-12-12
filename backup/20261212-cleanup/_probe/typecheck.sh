#!/bin/bash
set -e
export PATH=/home/hp/miniconda3/envs/goadminui/bin:/home/hp/.local/bin:$PATH
cd /home/hp/go-admin/web
NAPI_RS_FORCE_WASI=1 pnpm run type-check
