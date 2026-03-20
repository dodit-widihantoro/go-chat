const { createApp } = Vue;
const { createRouter, createWebHistory,createWebHashHistory } = VueRouter;
document.addEventListener("DOMContentLoaded", function(event) { 
    // Destructure createApp from the global Vue object
    console.log("==GO-CHATBOT==");

        const routes = [
            { path: '/', component: pHome },
            { path: '/about', component: pAbout }
        ];

        const router = createRouter({
            // Use the correct history implementation
            history: createWebHashHistory(),
            routes
        });

    var app = createApp({

      data() { // data must be a function that returns an object in Vue 3
        return {
          Title : 'GO-CHATBOT',
          Name : ''
        };        
      },
      components: {
        'c-header': cHeader,'c-menu': cMenu,
        'f-key-value': fKeyValue
      }
    });
    app.use(router);
    app.mount('#app');
});