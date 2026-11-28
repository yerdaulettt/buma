import http from 'k6/http';
import { sleep, check } from 'k6';
import { vu } from 'k6/execution'

import { SharedArray } from 'k6/data'

const users = new SharedArray('Users', function() {
  let array = []

  for (let i = 1; i <= 20; i++) {
    array.push({email: String(i), password: String(i)})
  }

  return array
});

export const options = {
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(99)<500'],
    checks: ['rate>0.95']
  },
  stages: [
    {duration: '10s', target: 5},
    {duration: '5s', target: 20},
    {duration: '20s', target: 20},
    {duration: '10s', target: 10},
    {duration: '5s', target: 0},
  ]
};

export default function() {
  const url = 'http://localhost:8081';

  const body = JSON.stringify({
    "email": users[vu.idInTest - 1].email,
    "password": users[vu.idInTest - 1].password
  });

  const contentType = {
    headers: {'Content-Type': 'application/json'}
  };

  let login = http.post(`${url}/api/login`, body, contentType);
  check(login, { "status 200": (login) => login.status === 200 });

  const token = login.json().access;
  const params = {
    headers: {"Authorization": `Bearer ${token}`}
  };

  let res = http.get(`${url}/api/my/images`, params);
  check(res, { "status 200": (res) => res.status === 200 });
  sleep(1);

  res = http.get(`${url}/api/my/images?page=2&size=20`, params);
  check(res, { "status 200": (res) => res.status === 200 });
  sleep(1);

  res = http.get(`${url}/api/my/images?page=3&size=20`, params);
  check(res, { "status 200": (res) => res.status === 200 });
  sleep(1);

  res = http.get(`${url}/api/my/albums`, params);
  check(res, { "status 200": (res) => res.status === 200 });
}