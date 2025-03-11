<template>
  <div id="app">
    <header>
      <h1>MindMosaic</h1>
      <div class="subtitle">Your Digital Thought Canvas</div>
    </header>
    
    <main>
      <div class="status-card">
        <h2>Backend Status</h2>
        <div class="status" :class="statusClass">
          {{ status }}
        </div>
        <button @click="checkBackendStatus" class="refresh-btn">Refresh Status</button>
      </div>

      <div class="api-response" v-if="apiData">
        <h3>API Response:</h3>
        <pre>{{ JSON.stringify(apiData, null, 2) }}</pre>
      </div>
    </main>

    <footer>
      <p>MindMosaic Demo &copy; {{ new Date().getFullYear() }}</p>
    </footer>
  </div>
</template>

<script>
import axios from 'axios';

export default {
  name: 'App',
  data() {
    return {
      status: 'Checking...',
      statusClass: 'unknown',
      apiData: null,
      apiBaseUrl: import.meta.env.VITE_API_BASE_URL || '/api'
    };
  },
  mounted() {
    this.checkBackendStatus();
  },
  methods: {
    async checkBackendStatus() {
      this.status = 'Checking...';
      this.statusClass = 'unknown';
      
      try {
        const response = await axios.get(`${this.apiBaseUrl}/api`);
        this.apiData = response.data;
        this.status = 'Connected';
        this.statusClass = 'connected';
      } catch (error) {
        console.error('Error connecting to backend:', error);
        this.status = 'Disconnected';
        this.statusClass = 'disconnected';
        this.apiData = null;
      }
    }
  }
};
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-align: center;
  color: #2c3e50;
  margin: 0;
  padding: 0;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

body {
  margin: 0;
  padding: 0;
  background-color: #f5f5f5;
}

header {
  background: linear-gradient(135deg, #6e8efb, #a777e3);
  color: white;
  padding: 2rem 0;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

h1 {
  margin: 0;
  font-size: 2.5rem;
}

.subtitle {
  font-size: 1.2rem;
  opacity: 0.8;
  margin-top: 0.5rem;
}

main {
  flex: 1;
  padding: 2rem;
  max-width: 800px;
  margin: 0 auto;
  width: 100%;
  box-sizing: border-box;
}

.status-card {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  margin-bottom: 2rem;
}

.status {
  font-size: 1.2rem;
  font-weight: bold;
  margin: 1rem 0;
  padding: 0.5rem;
  border-radius: 4px;
}

.unknown {
  background-color: #f8f9fa;
  color: #6c757d;
}

.connected {
  background-color: #d4edda;
  color: #155724;
}

.disconnected {
  background-color: #f8d7da;
  color: #721c24;
}

.refresh-btn {
  background-color: #6e8efb;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 1rem;
  transition: background-color 0.3s;
}

.refresh-btn:hover {
  background-color: #5a75d5;
}

.api-response {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  text-align: left;
}

pre {
  background-color: #f8f9fa;
  padding: 1rem;
  border-radius: 4px;
  overflow-x: auto;
}

footer {
  padding: 1rem;
  background-color: #f8f9fa;
  border-top: 1px solid #dee2e6;
  font-size: 0.9rem;
  color: #6c757d;
}
</style>
