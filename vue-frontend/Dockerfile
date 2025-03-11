# Build stage - using a specific Vue CLI version known to work
FROM node:16-alpine AS build

WORKDIR /app

# Install Vue CLI globally first
RUN npm install -g @vue/cli@5.0.8

# Create a new Vue project directly (non-interactive)
RUN vue create -n -d frontend

# Move to the project directory
WORKDIR /app/frontend

# Copy our App.vue over the default one
COPY src/App.vue src/

# Copy our main.js over the default one
COPY src/main.js src/

# Create a simple .env file with API URL
RUN echo 'VUE_APP_API_BASE_URL=/api' > .env

# Install axios dependency required by our App.vue
RUN npm install --save axios

# Build the app
RUN npm run build

# Production stage
FROM nginx:stable-alpine

# Copy built assets from the build stage
COPY --from=build /app/frontend/dist /usr/share/nginx/html

# Copy custom nginx config if needed
# COPY nginx.conf /etc/nginx/conf.d/default.conf

# Expose port
EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
