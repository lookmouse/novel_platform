import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
      {
          path:'/main',
          name:'main',
          component:()=>import('../pages/Main.vue')
      },
      {
          path: '/',
          redirect: '/main' // 访问根路径时，自动跳转到/main
      },
      {
          path: '/book_detail/:id', // 动态路由匹配书籍ID
          name: 'book-detail',
          component: () => import('../pages/BookDetail.vue')
      },
      {
          path: '/author/book/:id',
          name: 'AuthorBookManage',
          component: () => import('../pages/AuthorBookManage.vue')
      },
      {
          path: '/reader/:chapterId', // 动态路由匹配章节ID
          name: 'reader',
          component: () => import('../pages/Reader.vue')
      },
      {
          path: '/author',
          name: 'author',
          // 对应截图中的 Author.vue
          component: () => import('../pages/Author.vue')
      },
      {
          path: '/admin',
          name: 'admin',
          // 对应截图中的 Admin.vue
          component: () => import('../pages/Admin.vue')
      },
      {
          path: '/user',
          name: 'user',
          // 对应截图中的 User.vue
          component: () => import('../pages/User.vue')
      }
  ],

})

export default router
