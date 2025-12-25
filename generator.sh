#!/bin/bash
rm -rf client cmd models restapi
swagger generate server -f wazo-confd.json -A wazoapi
swagger generate client -f wazo-confd.json -A wazoapi
