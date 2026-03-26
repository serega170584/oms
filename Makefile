# DO NOT EDIT.
# To add your own targets add `<filename>.mk` file to `./scripts/usr/` directory.
default: help

include scripts/system/*.mk
include scripts/usr/*.mk
