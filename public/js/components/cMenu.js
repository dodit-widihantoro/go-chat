const cMenu = {
  template: `
    <button @click="increment">
      Count is: {{ count }}
    </button>
  `,
  data() {
    return {
      count: 0
    };
  },
  methods: {
    increment() {
      this.count++;
    }
  }
};