CWD=$(pwd)
DIST="$CWD/dist"

mkdir -p $DIST

cd internal
dix wire
go build -o "$DIST/nagare-core" ./main.go 
cd -