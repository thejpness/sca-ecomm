<script setup lang="ts">
import { onMounted, ref } from "vue";
import api from "../api/client";
const products = ref<any[]>([]);
onMounted(async () => {
  const { data } = await api.get("/api/products");
  products.value = data;
});
</script>

<template>
  <div class="container">
    <h1>Products</h1>
    <div class="grid">
      <div v-for="p in products" :key="p.id" class="card">
        <h3>{{ p.name }}</h3>
        <p>{{ p.description }}</p>
        <strong>£{{ (p.priceCents ?? p.price_cents) / 100 }}</strong>
        <button @click="$emit('add', p)">Add to cart</button>
      </div>
    </div>
  </div>
</template>
