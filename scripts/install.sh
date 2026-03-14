#!/bin/bash

echo "Installing DevFocus..."

git clone https://github.com/adarsh0011/devfocus.git
cd devfocus

go build -o devfocus

sudo mv devfocus /usr/local/bin/

echo "DevFocus installed successfully."
