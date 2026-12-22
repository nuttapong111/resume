/** Everything on the page that is not a project. Edit this file to change it. */
export const profile = {
  name: 'นัทธพงศ์ ศิลป์วุฒิ',
  role: 'Project Manager และ Business Analyst',
  intro: 'เริ่มจากวิศวกรคุมงานก่อสร้าง ตอนนี้ดูแลโปรเจกต์ซอฟต์แวร์และ AI ให้ทั้งภาครัฐและเอกชน วางแผนงานเป็นหลัก และลงมือเขียนระบบเองได้ด้วย',
  photo: '/images/me.jpg',
  email: import.meta.env.VITE_CONTACT_EMAIL ?? '',
  github: 'https://github.com/nuttapong111',
}

export const facts = [
  { tone: 'amber', label: 'ตอนนี้', title: 'Project Manager ที่ Promes', text: 'ดูแลโปรเจกต์ AI และข้อมูลของภาครัฐ' },
  { tone: 'blue', label: 'ปี 2022 – 2025', title: 'ดูแลมาแล้ว 17 โปรเจกต์', text: 'ทีมละ 5 ถึง 7 คน งบโปรเจกต์ละ 5 ถึง 15 ล้านบาท' },
]

export const jobs = [
  {
    period: 'ต.ค. 2026 – ปัจจุบัน', role: 'Project Manager', company: 'Promes',
    about: 'ภาครัฐ โปรเจกต์ AI และข้อมูลของหน่วยงานกำกับดูแลด้านสุขภาพและรัฐวิสาหกิจด้านไฟฟ้า',
    work: [
      'เข้ารับช่วงโครงการ Big Data และ AI ในระยะสุดท้าย และปิดงานภายใน 2 เดือน',
      'สร้างแชตบอต AI ด้วย Dify และปรับ Prompt, Workflow กับคลังความรู้ตามผลทดสอบ',
      'เขียนและทดสอบเกณฑ์ให้ AI ตรวจเอกสารคำขออนุญาตเบื้องต้น',
      'ดูแลงานซอฟต์แวร์ของแพลตฟอร์ม AI ที่ติดตั้งภายในองค์กรของลูกค้า และงานบำรุงรักษาระบบรายปี',
    ],
  },
  {
    period: '2025', role: 'Project Manager', company: 'Perfectcomsolution', about: '7 โปรเจกต์ ทั้งภาครัฐและเอกชน',
    work: ['เก็บความต้องการจากลูกค้า', 'วางแผน ติดตาม และส่งมอบงานตั้งแต่เริ่มจนจบ', 'ประสานงานข้ามทีมและแก้ปัญหาให้งานเดินตามแผน'],
  },
  {
    period: '2024 – 2025', role: 'Business Analyst และ Project Manager', company: 'Komgrip Technology', about: '5 โปรเจกต์ภาครัฐ',
    work: ['วิเคราะห์ความต้องการ ออกแบบ Wireframe และ Workflow', 'วางแผนและติดตามความคืบหน้า', 'พัฒนา API ด้วย Go'],
  },
  {
    period: '2022 – 2024', role: 'Business Analyst และ Project Manager', company: 'Infraplus', about: '5 โปรเจกต์ภาครัฐ',
    work: ['พัฒนาโมเดลวิเคราะห์ผิวถนนด้วย Python', 'เก็บความต้องการ ออกแบบ Wireframe และวางแผนงาน'],
  },
  {
    period: '2019 – 2022', role: 'วิศวกรโยธา', company: 'Stonhenge Inter', about: 'งานก่อสร้าง',
    work: ['ตรวจงานก่อสร้างตามมาตรฐานวิศวกรรมและตรวจแบบ', 'ติดตามแผนงานด้วย S-curve'],
  },
]

export const skills = [
  { icon: 'M4 6h10M8 12h10M12 18h8', title: 'บริหารโครงการ', text: 'วางแผน ติดตามงาน จัดการความเสี่ยง จนถึงส่งมอบ', tags: ['S-curve', 'UAT', 'Risk'] },
  { icon: 'M11 4.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13M16 16l4.5 4.5', title: 'วิเคราะห์ธุรกิจ', text: 'คุยกับลูกค้า สรุปความต้องการ และออกแบบระบบ', tags: ['Requirements', 'Wireframe'] },
  { icon: 'M5 5h14v10H11l-4 4v-4H5zM9 10h.01M12 10h.01M15 10h.01', title: 'งาน AI', text: 'สร้างแชตบอตและเขียนเกณฑ์ให้ AI ตรวจเอกสาร', tags: ['Dify', 'Prompt design'] },
  { icon: 'M8 7l-5 5 5 5M16 7l5 5-5 5M13.5 5l-3 14', title: 'พัฒนาระบบ', text: 'เขียน API และวิเคราะห์ข้อมูลเองได้', tags: ['Go', 'Node.js', 'Python'] },
]

export const education = [
  { year: '2026', title: 'MBA', school: 'Woolf University (WeStride Institute of Technology)' },
  { year: '2017 – 2019', title: 'วิศวกรรมโยธา ปริญญาตรี', school: 'จุฬาลงกรณ์มหาวิทยาลัย' },
  { year: '2013 – 2017', title: 'วิศวกรรมสิ่งแวดล้อม ปริญญาตรี', school: 'จุฬาลงกรณ์มหาวิทยาลัย' },
]

export const certificates = [
  { image: '/images/cert1.jpg', title: 'Project Management Essentials', from: 'Skooldio, 2025' },
  { image: '/images/cert5.jpg', title: 'HTML, CSS และ JavaScript', from: 'FutureSkill, 2024' },
  { image: '/images/cert4.jpg', title: 'Data Science for Everyone', from: 'FutureSkill, 2023' },
  { image: '/images/cert2.jpg', title: 'Vue.js Framework', from: 'FutureSkill, 2023' },
  { image: '/images/cert3.jpg', title: 'R Programming', from: 'FutureSkill, 2023' },
]
