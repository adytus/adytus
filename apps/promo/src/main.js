import { mount } from 'svelte';
import App from './App.svelte';
import '../../web/src/themes.css';
import './promo.css';

mount(App, { target: document.querySelector('#app') });
