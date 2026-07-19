import { gsap } from 'gsap';

export function magnetic(node: HTMLElement) {
    const onMouseMove = (e: MouseEvent) => {
        const { clientX, clientY } = e;
        const rect = node.getBoundingClientRect();
        const x = clientX - (rect.left + rect.width / 2);
        const y = clientY - (rect.top + rect.height / 2);
        
        // Tarik lembut mengikuti posisi kursor (maksimal pergeseran 12px)
        gsap.to(node, {
            x: x * 0.35,
            y: y * 0.35,
            duration: 0.3,
            ease: "power2.out"
        });
    };
    
    const onMouseLeave = () => {
        // Kembalikan ke posisi awal secara elastis
        gsap.to(node, {
            x: 0,
            y: 0,
            duration: 0.5,
            ease: "elastic.out(1, 0.3)"
        });
    };
    
    node.addEventListener('mousemove', onMouseMove);
    node.addEventListener('mouseleave', onMouseLeave);
    
    return {
        destroy() {
            node.removeEventListener('mousemove', onMouseMove);
            node.removeEventListener('mouseleave', onMouseLeave);
        }
    };
}
