CWD=$(pwd)
DIST="$CWD/dist"
mkdir -p ~/.local/bin

install_local(){
    echo "Installing Nagare (local)"
    cp "$DIST/nagare-core" ~/.local/bin/

    echo "DONE"
}


if [ -d "$DIST" ]; then
    install_local
    exit 0
fi