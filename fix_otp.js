const fs = require('fs');

async function fixOTP() {
    const res = await fetch('https://raw.githubusercontent.com/saadeghi/daisyui/refs/heads/master/packages/daisyui/src/components/otp.css');
    let css = await res.text();
    
    // Replace DaisyUI specific layer with standard components layer
    css = css.replace(/@layer daisyui\.l1\.l2\.l3 \{/g, '@layer components {');
    
    let appCss = fs.readFileSync('fe/src/app.css', 'utf-8');
    
    // Remove old polyfill
    const startIndex = appCss.indexOf('@layer components {\n  .otp {');
    if (startIndex !== -1) {
        appCss = appCss.substring(0, startIndex);
    }
    
    appCss += '\n' + css;
    fs.writeFileSync('fe/src/app.css', appCss);
    console.log("OTP CSS updated perfectly!");
}
fixOTP();
