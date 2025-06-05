#!/bin/bash

cd private_skypilot
git fetch
git checkout master
git pull origin master
cd ..
git add private_skypilot
git commit -m "Update submodule private_skypilot to latest version"

