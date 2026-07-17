// app.js — Blog interactions
document.addEventListener('DOMContentLoaded', function() {

    // Mobile nav toggle
    const toggle = document.getElementById('navToggle');
    const navLinks = document.getElementById('navLinks');
    const navActions = document.querySelector('.nav-actions');
    if (toggle) {
        toggle.addEventListener('click', () => {
            navLinks?.classList.toggle('open');
            navActions?.classList.toggle('open');
            toggle.textContent = navLinks?.classList.contains('open') ? '✕' : '☰';
        });
    }

    // Auto-dismiss alerts
    document.querySelectorAll('.alert').forEach(alert => {
        setTimeout(() => {
            alert.style.transition = 'opacity 0.5s ease, max-height 0.5s ease';
            alert.style.opacity = '0';
            alert.style.maxHeight = '0';
            alert.style.overflow = 'hidden';
            setTimeout(() => alert.remove(), 600);
        }, 4000);
    });

    // Color picker sync
    document.querySelectorAll('input[type="color"]').forEach(picker => {
        const textInput = picker.parentElement.querySelector('input[type="text"]');
        if (textInput) {
            picker.addEventListener('input', () => { textInput.value = picker.value; });
            textInput.addEventListener('input', () => {
                if (/^#[0-9a-f]{6}$/i.test(textInput.value)) {
                    picker.value = textInput.value;
                }
            });
        }
    });

    // Smooth scroll for hash links
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
        anchor.addEventListener('click', function(e) {
            const target = document.querySelector(this.getAttribute('href'));
            if (target) {
                e.preventDefault();
                target.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }
        });
    });

    // Animate elements on scroll
    const observer = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                entry.target.style.animation = 'fadeIn 0.5s ease forwards';
                observer.unobserve(entry.target);
            }
        });
    }, { threshold: 0.1 });

    document.querySelectorAll('.article-card, .stat-card, .category-card').forEach(el => {
        el.style.opacity = '0';
        observer.observe(el);
    });

    // Reading progress bar for articles
    if (document.querySelector('.article-content')) {
        const bar = document.createElement('div');
        bar.style.cssText = 'position:fixed;top:0;left:0;height:3px;background:linear-gradient(90deg,#7c3aed,#a855f7);z-index:9999;transition:width 0.1s;width:0';
        document.body.appendChild(bar);
        window.addEventListener('scroll', () => {
            const scroll = window.scrollY;
            const height = document.body.scrollHeight - window.innerHeight;
            bar.style.width = (scroll / height * 100) + '%';
        });
    }

    // Back to top
    const backToTop = document.createElement('button');
    backToTop.innerHTML = '↑';
    backToTop.style.cssText = `
        position:fixed;bottom:24px;right:24px;
        width:40px;height:40px;
        border-radius:50%;
        background:linear-gradient(135deg,#7c3aed,#a855f7);
        color:#fff;border:none;
        font-size:1.1rem;cursor:pointer;
        box-shadow:0 4px 16px rgba(124,58,237,0.4);
        z-index:90;
        opacity:0;transition:opacity 0.3s ease;
        display:flex;align-items:center;justify-content:center;
    `;
    document.body.appendChild(backToTop);
    window.addEventListener('scroll', () => {
        backToTop.style.opacity = window.scrollY > 400 ? '1' : '0';
    });
    backToTop.addEventListener('click', () => window.scrollTo({ top: 0, behavior: 'smooth' }));
});
