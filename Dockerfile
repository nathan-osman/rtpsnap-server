FROM golang:latest

# Make a standalone executable
ENV CGO_ENABLED=0

# Define the working directory
WORKDIR /usr/src/app

# Copy the Go module files (but not the source code); this enables the
# installation of dependencies to be cached and only rebuilt when the
# dependencies change
COPY go.mod go.sum ./

# Fetch the packages needed to build the application
RUN go mod download && go mod verify

# Copy the rest of the source code
COPY . .

# Now build the application
RUN go build -v -o rtpsnap-server


# Create the final container image
FROM alpine:latest

# Change this to switch snapweb version installed
ARG SNAPWEB_VERSION=v0.9.2

# Install the required packages
RUN apk add --no-cache \
  gstreamer-tools \
  gst-plugins-good \
  snapcast

# Install Snapweb into the doc_root
RUN \
  wget -q https://github.com/badaix/snapweb/releases/download/${SNAPWEB_VERSION}/snapweb.zip && \
  unzip snapweb.zip -od /usr/share/snapserver/snapweb && \
  rm snapweb.zip

# Copy the rtpsnap-server binary
COPY --from=0 /usr/src/app/rtpsnap-server /usr/local/bin/

# In addition to the ports indicated by the configuration file, there are
# several ports always exposed (from Snapcast server)
EXPOSE 1704
EXPOSE 1705
EXPOSE 1780

# Persistent data is stored in /data
VOLUME /data

# Binary to run on launch
ENTRYPOINT ["/usr/local/bin/rtpsnap-server"]
