const API_URL = 'http://localhost:7500/api';

async function request(method, path, body = null, token = null, retries = 2) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const options = { method, headers, signal: AbortSignal.timeout(300000) }; // 5 min timeout
  if (body) options.body = JSON.stringify(body);

  for (let attempt = 0; attempt <= retries; attempt++) {
    try {
      const res = await fetch(`${API_URL}${path}`, options);
      const json = await res.json();
      if (!res.ok || !json.success) {
        throw new Error(`API Error [${method} ${path}]: ${json.error || res.statusText}`);
      }
      return json.data;
    } catch (err) {
      if (attempt < retries && (err.message === 'fetch failed' || err.name === 'TimeoutError')) {
        console.log(`   ⏳ Retry ${attempt + 1}/${retries} for ${method} ${path}...`);
        await new Promise(r => setTimeout(r, 3000));
        continue;
      }
      throw err;
    }
  }
}

// Generate Questions Array
function generateQuestions() {
  const slides = [];
  
  // 25 Single Choice
  for (let i = 1; i <= 25; i++) {
    slides.push({
      type: 'question',
      data: {
        question_text: `Single Choice Question ${i}`,
        question_type: 'multiple_choice',
        choice_a: 'Option A', choice_b: 'Option B', choice_c: 'Option C', choice_d: 'Option D', choice_e: 'Option E',
        correct_choice: 'A',
        time_limit: 1
      }
    });
  }
  
  // 25 Multiple Answers
  for (let i = 26; i <= 50; i++) {
    slides.push({
      type: 'question',
      data: {
        question_text: `Multiple Answer Question ${i}`,
        question_type: 'multiple_choice',
        choice_a: 'Option A', choice_b: 'Option B', choice_c: 'Option C', choice_d: 'Option D', choice_e: 'Option E',
        correct_choice: 'A,B',
        time_limit: 1
      }
    });
  }
  
  // 20 Essay (without expected_answer so the participant test can match by length > 5)
  for (let i = 1; i <= 20; i++) {
    slides.push({
      type: 'question',
      data: {
        question_text: `Essay Question ${i}`,
        question_type: 'essay',
        expected_answer: '',
        time_limit: 1
      }
    });
  }
  
  return slides;
}

async function runTest() {
  try {
    console.log('🚀 Starting Automation E2E Test...\n');
    
    // ------------------------------------------------------------------
    // ADMIN FLOW
    // ------------------------------------------------------------------
    console.log('=> [1/6] Admin Login');
    const adminRes = await request('POST', '/auth/login', { email: 'admin', password: 'password123' });
    const adminToken = adminRes.token;
    console.log('   ✅ Success\n');

    console.log('=> [2/6] Admin Create Post-Test Room & Content');
    const induksiRoomRes = await request('POST', '/admin/rooms', { title: 'Auto Post-Test', type: 'post-test', question_limit: 0 }, adminToken);
    const induksiRoomId = induksiRoomRes.id;
    const induksiSlides = generateQuestions();
    await request('POST', `/admin/rooms/${induksiRoomId}/save-content`, { settings: { question_limit: 0 }, slides: induksiSlides }, adminToken);
    console.log(`   ✅ Success (Post-Test Room ID: ${induksiRoomId} with 70 Questions)\n`);

    console.log('=> [3/6] Admin Create Refreshment Room & Content');
    const refreshRoomRes = await request('POST', '/admin/rooms', { title: 'Auto Refreshment', type: 'refreshment', question_limit: 0 }, adminToken);
    const refreshRoomId = refreshRoomRes.id;
    const refreshSlides = [{ type: 'video', url: 'https://www.w3schools.com/html/mov_bbb.mp4' }, ...generateQuestions()];
    await request('POST', `/admin/rooms/${refreshRoomId}/save-content`, { settings: { question_limit: 0 }, slides: refreshSlides }, adminToken);
    console.log(`   ✅ Success (Refreshment Room ID: ${refreshRoomId} with 1 Video & 70 Questions)\n`);

    console.log('=> [4/6] Admin Create Training Session (Generate Code)');
    const sessionDate = new Date();
    sessionDate.setFullYear(sessionDate.getFullYear() + 1);
    const sessionRes = await request('POST', '/admin/sessions', {
      title: 'Auto Test Session',
      start_date: new Date().toISOString(),
      end_date: sessionDate.toISOString(),
      room_ids: [induksiRoomId, refreshRoomId]
    }, adminToken);
    const sessionCode = sessionRes.code;
    console.log(`   ✅ Success (Session Code: ${sessionCode})\n`);


    // ------------------------------------------------------------------
    // USER FLOW
    // ------------------------------------------------------------------
    const testEmail = `auto_test_${Date.now()}@example.com`;
    const testPassword = 'Password123!';
    
    console.log('=> [5/6] User Register & Verify OTP');
    await request('POST', '/auth/register', { name: 'Auto Test User', email: testEmail, password: testPassword });
    const otpRes = await request('GET', `/testing/get-otp?email=${encodeURIComponent(testEmail)}`);
    const otpCode = otpRes.otp;
    const userRes = await request('POST', '/auth/verify-otp', { email: testEmail, code: otpCode });
    const userToken = userRes.token;
    console.log(`   ✅ Success (Registered & Verified: ${testEmail})\n`);

    console.log('=> [6/6] User Complete Profile');
    await request('PUT', '/profile', {
      alias_name: 'AutoTester',
      full_name: 'Auto Test User',
      company_name: 'PT. Test Automation',
      department: 'IT',
      division: 'Engineering',
      permit_id: 'PERMIT-001',
      job_position: 'Tester',
      position: 'Staff',
      work_sector: 'Teknologi'
    }, userToken);
    console.log('   ✅ Success\n');

    console.log('=> [7/6] User Join Session & Get Enrolled Rooms'); // Actually more than 6 steps
    await request('POST', '/sessions/join', { code: sessionCode }, userToken);
    const enrolledRes = await request('GET', '/participant/rooms', null, userToken);
    console.log(`   ✅ Joined Session successfully\n`);

    const pInduksiId = enrolledRes.find(r => r.Room?.type === 'post-test').Room.id;
    const pRefreshId = enrolledRes.find(r => r.Room?.type === 'refreshment').Room.id;

    // ------------------------------------------------------------------
    // EXECUTION - INDUKSI FAIL
    // ------------------------------------------------------------------
    console.log('=> [8/6] User Takes Post-Test (Simulate FAIL < 85%)');
    const getInduksiRes = await request('GET', `/participant/rooms/${pInduksiId}`, null, userToken);
    const induksiQuestions = getInduksiRes.questions;
    
    // We want < 85%. Total 70 questions. 85% of 70 is 59.5. So we need <= 59 correct.
    // Target: < 85%. 70 questions × weights, need ≤ 59/70 equivalent.
    // Strategy: answer all 50 non-essay with 'A' (will partially match 'A,B' multi-answer).
    // Leave essays unanswered (defaults to '-') to keep score low.
    const failAnswers = {};
    for (let i = 0; i < induksiQuestions.length; i++) {
        const q = induksiQuestions[i];
        if (i < 50) {
            if (q.question_type === 'essay') {
                failAnswers[q.id] = '-'; // skip essay to lower score
            } else {
                failAnswers[q.id] = i < 25 ? 'A' : 'A,B'; // first 25 single, next 25 multi
            }
        } else {
            failAnswers[q.id] = 'Z'; // Totally wrong
        }
    }
    
    // Submit
    const induksiSubmitRes = await request('POST', `/participant/rooms/${pInduksiId}/submit`, { answers: failAnswers }, userToken);
    if (!induksiSubmitRes.is_passed) {
        console.log(`   ✅ Success (Failed as expected. Score: ${induksiSubmitRes.total_score})\n`);
    } else {
        throw new Error('Failed to fail the exam. User passed unexpectedly.');
    }

    // ------------------------------------------------------------------
    // EXECUTION - INDUKSI RETAKE (PASS)
    // ------------------------------------------------------------------
    console.log('=> [9/6] User Retakes Post-Test (Simulate PASS >= 85%)');
    await request('POST', `/participant/room/${pInduksiId}/retake`, null, userToken);
    
    const retakeRes = await request('GET', `/participant/rooms/${pInduksiId}`, null, userToken);
    const retakeQuestions = retakeRes.questions;
    const passAnswers = {};
    
    // expected_answer is not exposed to participant, so use a long answer for essay
    for (let i = 0; i < retakeQuestions.length; i++) {
        const q = retakeQuestions[i];
        if (q.question_type === 'essay') passAnswers[q.id] = 'This is my essay answer which is definitely long enough';
        else passAnswers[q.id] = q.question_text.includes('Single') ? 'A' : 'A,B';
    }

    const retakeSubmitRes = await request('POST', `/participant/rooms/${pInduksiId}/submit`, { answers: passAnswers }, userToken);
    if (retakeSubmitRes.is_passed) {
        console.log(`   ✅ Success (Passed Retake. Score: ${retakeSubmitRes.total_score})\n`);
    } else {
        throw new Error(`Failed to pass the retake! Score: ${retakeSubmitRes.total_score}`);
    }

    // ------------------------------------------------------------------
    // EXECUTION - REFRESHMENT PASS
    // ------------------------------------------------------------------
    console.log('=> [10/6] User Takes Refreshment (Simulate PASS >= 85%)');
    const getRefRes = await request('GET', `/participant/rooms/${pRefreshId}`, null, userToken);
    const refQuestions = getRefRes.questions;
    
    const refPassAnswers = {};
    for (let i = 0; i < refQuestions.length; i++) {
        const q = refQuestions[i];
        if (q.question_type === 'essay') refPassAnswers[q.id] = 'This is my essay answer which is definitely long enough';
        else refPassAnswers[q.id] = q.question_text.includes('Single') ? 'A' : 'A,B';
    }

    const refSubmitRes = await request('POST', `/participant/rooms/${pRefreshId}/submit`, { answers: refPassAnswers }, userToken);
    if (refSubmitRes.is_passed) {
        console.log(`   ✅ Success (Passed Refreshment. Score: ${refSubmitRes.total_score})\n`);
    } else {
        throw new Error(`Failed to pass refreshment! Score: ${refSubmitRes.total_score}`);
    }

    // ------------------------------------------------------------------
    // VERIFY CERTIFICATE
    // ------------------------------------------------------------------
    console.log('=> [11/6] Verify Certificate Generation');
    const certRes = await request('GET', '/participant/certificates', null, userToken);
    if (certRes && certRes.length > 0) {
        console.log(`   ✅ Success! Certificate generated: ${certRes[0].certificate_code}\n`);
    } else {
        throw new Error('Certificate was not generated!');
    }

    console.log('🎉 ALL AUTOMATION TESTS PASSED SUCCESSFULLY! 🎉');
  } catch (err) {
    console.error('\n❌ TEST FAILED:', err.message);
    process.exit(1);
  }
}

runTest();
