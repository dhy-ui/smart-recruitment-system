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

export const createJob = (data) => api.post('/jobs', data)
export const updateJob = (id, data) => api.put(`/jobs/${id}`, data)
export const deleteJob = (id) => api.delete(`/jobs/${id}`)
export const getJob = (id) => api.get(`/jobs/${id}`)
export const listJobs = (params) => api.get('/jobs', { params })
export const listHRJobs = (params) => api.get('/hr/jobs', { params })

export const listApplicationsForHR = (params) => api.get('/hr/applications', { params })
export const listApplicationsByJob = (id, params) => api.get(`/applications/job/${id}`, { params })

export const sendMessage = (data) => api.post('/chat/send', data)
export const getChatHistory = () => api.get('/chat/history')

export const getDownloadURL = (data) => api.post('/oss/download-url', data)

export default api
