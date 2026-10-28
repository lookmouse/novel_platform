// src/constants/dictionaries.js

// 使用 export 导出，变量名建议大写，表示这是常量
export const CATEGORY_OPTIONS = [
    { id: 1, name: '科幻小说' },
    { id: 2, name: '古典武侠' },
    { id: 3, name: '玄幻仙侠' },
    { id: 4, name: '赛博朋克' },
    { id: 5, name: '乡村风情' },
    { id: 6, name: '都市小说' }
]

//导出一个 Map 对象
export const CATEGORY_MAP = CATEGORY_OPTIONS.reduce((acc, cur) => {
    acc[cur.id] = cur.name
    return acc
}, {})