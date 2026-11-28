#!/bin/bash
set -euo pipefail

if [ $# -lt 1 ]; then
    echo "Usage: $0 <day>"
    exit 1
fi

DAY=$1
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DAY_DIR="$SCRIPT_DIR/solutions/day$DAY"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)" # if the script lives in 2025/

if [ -d "$DAY_DIR" ]; then
    echo "$DAY_DIR already exists, overwrite? (y/n)"
    read -r response
    if [ "$response" != "y" ]; then
        echo "aborting..."
        exit
    fi
fi

if [ -d "$DAY_DIR" ] && rm -r "$DAY_DIR"; then
    echo "removed existing $DAY_DIR"
fi

pushd "$SCRIPT_DIR/solutions" >/dev/null

cp -r template day$DAY
pushd "day$DAY" >/dev/null
mv dayXX.go "day$DAY.go"
sed -i.bak "s/XX/$DAY/g" "day$DAY.go" && rm "day$DAY.go.bak"
echo "created $PWD/day$DAY.go"
popd >/dev/null

pushd "$ROOT" >/dev/null
mkdir -p "inputs/2025/solutions/day$DAY" && cd "$_"
echo "paste input, then Ctrl+D:"
cat >input.txt
ln -s "../../../inputs/2025/solutions/day$DAY/input.txt" "$DAY_DIR/input.txt"
echo "created $PWD/input.txt and symlinked"
popd >/dev/null

echo "done. remember to add to solutions/all/all.go"

popd >/dev/null
