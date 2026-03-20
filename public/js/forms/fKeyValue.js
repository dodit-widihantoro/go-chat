const fKeyValue = {
  template: `
  <form>
      <label>Name</label>
      <input type="textbox" v-model="Name" />
      <hr/>
      <label>Result</label>
      <textarea v-model="Name"></textarea>
  </form>
  `,
  data() {
    return {
          Name : ''
    };
  },
  methods: {
    increment() {
      this.count++;
    }
  }
};