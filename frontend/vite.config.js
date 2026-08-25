import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import { resolve } from 'path';

export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: 'dist/js',
    lib: {
      // Path to your source component
      entry: resolve(__dirname, 'App.vue'), 
      name: 'App',
      // The output filename format
      fileName: (format) => `my-component.${format}.js`,
    },
    rollupOptions: {
      // Externalize dependencies you don't want bundled
      external: ['vue'],
      output: {
        globals: {
          vue: 'Vue',
        },
      },
    },
  },
});
