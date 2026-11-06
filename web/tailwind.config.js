/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        tavern: {
          bg: '#0f1117',
          surface: '#181b23',
          card: '#1f2430',
          border: '#2e3440',
          primary: '#e06c75',
          accent: '#98c379',
          amber: '#e5c07b',
          purple: '#c678dd',
          cyan: '#56b6c2',
        }
      }
    },
  },
  plugins: [],
}
