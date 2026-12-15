import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { defineConfig } from 'vite';

const backend = process.env.E2E_BACKEND_URL || 'http://localhost:8080';
const sveltekitVersion = process.env.SVELTEKIT_VERSION;

const kit = {
	compilerOptions: {
		runes: ({ filename }) =>
			filename.split(/[/\\]/).includes('node_modules') ? undefined : true
	},
	adapter: adapter({ fallback: 'index.html' })
};

if (sveltekitVersion) {
	kit.version = { name: sveltekitVersion };
}

export default defineConfig({
	plugins: [sveltekit(kit), svelteTesting()],
	server: {
		proxy: {
			'/api': backend,
			'/ws': {
				target: backend.replace(/^http/, 'ws'),
				ws: true
			}
		}
	},
	test: {
		include: ['tests/components/**/*.test.ts'],
		environment: 'jsdom',
		globals: true,
		setupFiles: ['./tests/components/setup.ts']
	}
});
