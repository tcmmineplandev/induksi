import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-node';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// adapter-auto only supports some environments, see https://svelte.dev/docs/kit/adapter-auto for a list.
			// If your environment is not supported, or you settled on a specific environment, switch out the adapter.
			// See https://svelte.dev/docs/kit/adapters for more information about adapters.
			adapter: adapter()
		})
	],
	server: {
		port: 7300,
		strictPort: true,
		proxy: {
			// `changeOrigin` sengaja TIDAK dinyalakan. Opsi itu menimpa header Host
			// menjadi 127.0.0.1:7500, padahal backend menyusun URL berkas unggahan
			// dari Host tersebut (lihat handlers/room.go & handlers/presentation.go).
			// Akibatnya gambar tersimpan sebagai http://127.0.0.1:7500/... dan browser
			// mencarinya di mesin pemakai, bukan di server. Dengan Host asli
			// dibiarkan, URL yang tersimpan mengikuti alamat yang dipakai pemakai.
			'/api': {
				target: 'http://127.0.0.1:7500'
			},
			// Berkas unggahan disajikan backend lewat r.Static("/uploads", ...).
			// Diteruskan juga supaya gambar/video/slide bisa dimuat dari dev server.
			'/uploads': {
				target: 'http://127.0.0.1:7500'
			}
		}
	}
});
