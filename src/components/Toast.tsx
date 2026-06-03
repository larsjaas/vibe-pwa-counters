import React, { useEffect, useRef } from 'react';

interface ToastProps {
    message: string;
    onClose: () => void;
    duration?: number;
}

export const Toast: React.FC<ToastProps> = ({ message, onClose, duration = 3000 }) => {
    const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

    useEffect(() => {
        timerRef.current = setTimeout(onClose, duration);
        return () => {
            if (timerRef.current) clearTimeout(timerRef.current);
        };
    }, [onClose, duration]);

    const handleDismiss = () => {
        if (timerRef.current) clearTimeout(timerRef.current);
        onClose();
    };

    return (
        <div className="toast" onClick={handleDismiss}>
            <span className="toast-message">{message}</span>
            <button className="toast-close" onClick={handleDismiss}>&times;</button>
        </div>
    );
};
