export default {
  subtitle: 'Log in to the console with an administrator account',
  accountHint: 'Accounts for sub-districts, property managers and collection firms',

  // Left half: policy and public-service framing. Same restraint as the Chinese
  // copy — "in response to the new rules", never "official platform", and no
  // government emblem.
  hero: {
    brand: 'Bulky Waste Collection',
    badge: 'Public Service',
    eyebrow: 'Shanghai bulky waste · Designated drop-off · Consolidated hauling',
    eyebrowShort: 'Shanghai bulky waste collection · Public service',
    titleLine1: 'Bulky waste,',
    titleLine2: 'handled in your compound',
    subtitle: 'In response to the new Shanghai rules on bulky waste management, collection starts at designated drop-off points in residential compounds, and old furniture and appliances are tracked from drop-off through to recycling.',
    points: {
      spotTitle: 'Designated drop-off',
      spotDesc: 'One point per compound — keeps stairwells and fire lanes clear',
      haulTitle: 'Consolidated hauling',
      haulDesc: 'Scheduled pickups per point, nothing left on the ground',
      recycleTitle: 'Material recovery',
      recycleDesc: 'Dismantled and sorted, recyclables stay out of landfill'
    },
    footNote: 'Operations console · Residents use the WeChat mini program'
  },

  // The field is 账号 in Chinese but binds to `username`, and Username is what
  // a browser password manager expects to see next to it. It also accepts
  // staff numbers (YG001) without changing the field name.
  username: 'Username',
  usernamePlaceholder: 'Username / staff no.',
  password: 'Password',
  passwordPlaceholder: 'Enter password',
  captcha: 'Captcha',
  captchaPlaceholder: 'Enter captcha',
  captchaRefresh: 'Click to refresh the captcha',
  submit: 'Login',
  submitting: 'Logging in',
  forgotPassword: 'Contact the system administrator to reset your password',
  rememberDevice: 'Remember this browser (skip captcha)',
  trustedTip: 'This browser is trusted — no captcha needed',
  forgetDevice: 'Stop trusting',
  forgetDeviceDone: 'This browser is no longer trusted',
  rules: {
    username: 'Username is required',
    password: 'Password is required',
    captcha: 'Captcha is required'
  }
}
