import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [sveltekit()],
	server: {
		port: 5173,
		// Proxy /api to the Go devserver so the browser talks same-origin in dev.
		proxy: {
			'/api': 'http://localhost:3000'
		}
	}
});
