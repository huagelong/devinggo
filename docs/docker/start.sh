#!/bin/sh
set -eu

cd /app
./devinggo migrate:up
exec ./devinggo --gf.gmod=develop
