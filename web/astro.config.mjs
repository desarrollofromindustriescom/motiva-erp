// @ts-check
import { defineConfig, fontProviders } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';
import sitemap from '@astrojs/sitemap';

// https://astro.build/config
export default defineConfig({
   site: 'https://motivacredito.com',
   integrations: [sitemap()],
   vite: {
      plugins: [tailwindcss()],
   },
   fonts: [
      {
         provider: fontProviders.local(),
         name: 'Inter',
         cssVariable: '--custom-font-inter',
         options: {
            variants: [
               {
                  src: ['./src/assets/fonts/Inter/static/Inter_24pt-Light.ttf'],
                  weight: 300,
                  style: 'normal',
               },
               {
                  src: ['./src/assets/fonts/Inter/static/Inter_24pt-Regular.ttf'],
                  weight: 400,
                  style: 'normal',
               },
               {
                  src: ['./src/assets/fonts/Inter/static/Inter_24pt-Medium.ttf'],
                  weight: 500,
                  style: 'normal',
               },
               {
                  src: ['./src/assets/fonts/Inter/static/Inter_24pt-Bold.ttf'],
                  weight: 700,
                  style: 'normal',
               },
            ],
         },
      },
   ],
});
