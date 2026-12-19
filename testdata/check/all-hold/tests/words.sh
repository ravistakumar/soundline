n=$(printf 'one two three\n' | wc -w)
if [ "$n" -eq 3 ]; then
    echo "PASS words"
else
    echo "FAIL words: counted $n"
    exit 1
fi
