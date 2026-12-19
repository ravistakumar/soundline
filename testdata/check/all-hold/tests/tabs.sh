n=$(printf 'one\ttwo\n' | tr '\t' 'x' | wc -w)
if [ "$n" -ne 2 ]; then
    echo "tabs are not separators"
    exit 3
fi
