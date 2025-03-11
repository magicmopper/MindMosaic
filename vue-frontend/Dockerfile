# Build stage
FROM node:18-alpine AS build

WORKDIR /app

# Copy package.json and package-lock.json (if available)
COPY package*.json ./

# Install dependencies with verbose output
RUN npm install

# Install Vue CLI globally to ensure build commands work
RUN npm install -g @vue/cli

# Copy project files
COPY . .

# Show directory contents for debugging
RUN ls -la

# Build the app with detailed error output
RUN npm run build --verbose

# Production stage
FROM nginx:stable-alpine

# Copy built assets from the build stage
COPY --from=build /app/dist /usr/share/nginx/html

# Copy custom nginx config if needed
# COPY nginx.conf /etc/nginx/conf.d/default.conf

# Expose port
EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
