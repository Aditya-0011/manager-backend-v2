#!/bin/bash

shopt -s extglob

sudo rsync -a --exclude='move.sh' ~/manager-backend/ /root/manager-backend/
rm -rf ~/manager-backend/!(move.sh)

sudo /root/manager-backend/setup.sh