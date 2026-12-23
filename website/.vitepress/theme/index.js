import DefaultTheme from 'vitepress/theme'
import Layout from './Layout.vue'
import VersionNav from './components/VersionNav.vue'
import './custom.css'

export default {
  ...DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component('VersionNav', VersionNav)
  },
}
