#!/bin/sh
# A tiny tool for the command line's tests.
case "$1" in
hello) echo "hello, world" ;;
tabs)
	echo "tabs are not read" >&2
	exit 3
	;;
count) echo 3 ;;
*)
	echo "usage: widgets.sh hello|tabs|count" >&2
	exit 2
	;;
esac
