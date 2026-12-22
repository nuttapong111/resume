import { createApp } from 'vue'
import '@fontsource-variable/anuphan'
import { servicesKey } from '@/application/services'
import { apiServices } from '@/infrastructure/api'
import App from '@/presentation/App.vue'
import { makeRouter } from '@/presentation/router'
import '@/presentation/styles/main.css'

createApp(App).provide(servicesKey, apiServices).use(makeRouter(apiServices.account)).mount('#app')
