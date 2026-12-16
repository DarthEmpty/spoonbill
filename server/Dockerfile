# base image
FROM golang:1.27.2

# define the working directory
WORKDIR /server

# copy the go.mod and go.sum so that the packages to be installed
# are known in the container. ./ here is the WORKDIR, /app
COPY go.mod ./

# command to install modules
RUN go mod download

# copy source code into working dir
COPY . .

# build
RUN CGO_ENABLED=0 GOOS=linux go build

# run the compiled binary when the container starts
CMD ["./server"]