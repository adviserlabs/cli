#!/bin/bash

cd private-skypilot
git fetch
git checkout master
git pull origin master
cd ..
git add private-skypilot
git commit -m "Update submodule repo-B to latest version"


# How to run script:
# chmod +x update_subtree.sh
# ./update_subtree.sh
