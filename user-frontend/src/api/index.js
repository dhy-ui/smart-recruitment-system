import axios from 'axios'

const api = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 30000
})

api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  response => response.data,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error.response?.data || error)
  }
)

export const login = (data) => api.post('/login', data)
export const register = (data) => api.post('/register', data)
export const getUserInfo = () => api.get('/user/info')

export const listJobs = (params) => api.get('/jobs', { params })
export const getJob = (id) => api.get(`/jobs/${id}`)

export const createProfile = (data) => api.post('/profile', data)
export const updateProfile = (data) => api.put('/profile', data)
export const getProfile = () => api.get('/profile')

export const apply = (data) => api.post('/apply', data)
export const listMyApplications = (params) => api.get('/applications/my', { params })

export const getUploadURL = (data) => api.post('/oss/upload-url', data)

export default api
