import request from './request';

export function login(data) {
  return request.post('/auth/login', data);
}

export function getProfile() {
  return request.get('/auth/me');
}

export function getPublicSettings() {
  return request.get('/public/settings');
}

export function getCaptcha() {
  return request.get('/auth/captcha');
}

export function logout() {
  return request.post('/auth/logout');
}

export function changePassword(data) {
  return request.put('/auth/password', data);
}
