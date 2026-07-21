import requests

BASE_URL = 'http://localhost:7500/api'

# 1. Login
login_data = {
    'email': 'admin',
    'password': 'password123'
}
res = requests.post(f"{BASE_URL}/auth/login", json=login_data)
print("Login Status:", res.status_code)
print("Login Response:", res.json())

if res.status_code != 200:
    exit(1)

token = res.json()['data']['token']
headers = {'Authorization': f'Bearer {token}'}

# 2. Create Room (Materi)
room_data = {
    'title': 'Test Room',
    'type': 'induksi'
}
res = requests.post(f"{BASE_URL}/admin/rooms", json=room_data, headers=headers)
print("Create Room Status:", res.status_code)
print("Create Room Response:", res.text)

# 3. Create Session (if room succeeds)
if res.status_code == 201:
    room_id = res.json()['data']['id']
    session_data = {
        'title': 'Test Session',
        'room_ids': [room_id]
    }
    res = requests.post(f"{BASE_URL}/admin/sessions", json=session_data, headers=headers)
    print("Create Session Status:", res.status_code)
    print("Create Session Response:", res.text)
