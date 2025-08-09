# Dockerfile
FROM golang:1.24

# Set the working directory
WORKDIR /app

# Install the 'netcat-traditional' utility which is required by wait-for-it.sh
RUN apt-get update && apt-get install -y netcat-traditional

# Copy the go.mod and go.sum files to cache dependencies
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Copy the wait-for-it script and make it executable
COPY ./wait-for-it.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/wait-for-it.sh

# Build the application, specifying the main file
RUN go build -o /quiz-master ./main.go

# Expose the port the application runs on
EXPOSE 8080

# Command to run the application
# Use the wait-for-it script to ensure the database is ready
CMD ["/usr/local/bin/wait-for-it.sh", "db", "3306", "/quiz-master"]
