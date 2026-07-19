document.addEventListener('DOMContentLoaded', () => {
    // 1. Generate and Set Unique Universal Number (UUN)
    function generateUUN() {
        // Generates a 12-digit number as per the requirement
        return Math.floor(100000000000 + Math.random() * 900000000000).toString();
    }

    const uunElement = document.getElementById('userUUN');
    if(uunElement) {
        uunElement.textContent = generateUUN();
    }

    // 2. Theme Toggle
    const themeToggleBtn = document.getElementById('themeToggle');
    const body = document.body;

    themeToggleBtn.addEventListener('click', () => {
        if (body.classList.contains('dark-theme')) {
            body.classList.remove('dark-theme');
            body.classList.add('light-theme');
            themeToggleBtn.innerHTML = '<i class="fas fa-sun"></i>';
        } else {
            body.classList.remove('light-theme');
            body.classList.add('dark-theme');
            themeToggleBtn.innerHTML = '<i class="fas fa-moon"></i>';
        }
    });

    // 3. Network Mode Toggle (Online vs Mesh)
    const networkToggleBtn = document.getElementById('networkToggle');
    const connectionDot = document.getElementById('connectionDot');
    const connectionText = document.getElementById('connectionText');
    let isMeshMode = false;

    networkToggleBtn.addEventListener('click', () => {
        isMeshMode = !isMeshMode;
        if (isMeshMode) {
            connectionDot.className = 'status-dot mesh';
            connectionText.textContent = 'Mesh Network Active (Offline)';
            networkToggleBtn.innerHTML = '<i class="fas fa-project-diagram"></i>';
            networkToggleBtn.style.color = 'var(--mesh-color)';
        } else {
            connectionDot.className = 'status-dot online';
            connectionText.textContent = 'Online (E2EE Active)';
            networkToggleBtn.innerHTML = '<i class="fas fa-wifi"></i>';
            networkToggleBtn.style.color = '';
        }
    });

    // 4. Messaging and Auto-Delete
    const messageInput = document.getElementById('messageInput');
    const sendBtn = document.getElementById('sendBtn');
    const messagesContainer = document.getElementById('messagesContainer');
    const destructTimerSelect = document.getElementById('destructTimer');

    function formatTime(date) {
        let hours = date.getHours();
        let minutes = date.getMinutes();
        const ampm = hours >= 12 ? 'PM' : 'AM';
        hours = hours % 12;
        hours = hours ? hours : 12; // the hour '0' should be '12'
        minutes = minutes < 10 ? '0' + minutes : minutes;
        return hours + ':' + minutes + ' ' + ampm;
    }

    function createMessageElement(text, isSent, timerSeconds) {
        const msgDiv = document.createElement('div');
        msgDiv.className = `message ${isSent ? 'sent' : 'received'}`;

        const contentDiv = document.createElement('div');
        contentDiv.className = 'message-content';
        contentDiv.textContent = text;

        const metaDiv = document.createElement('div');
        metaDiv.className = 'message-meta';
        metaDiv.textContent = formatTime(new Date());

        if (isSent) {
            const checkIcon = document.createElement('i');
            checkIcon.className = 'fas fa-check-double';
            checkIcon.style.marginLeft = '5px';
            checkIcon.style.color = 'var(--accent-color)';
            metaDiv.appendChild(checkIcon);
        }

        msgDiv.appendChild(contentDiv);
        msgDiv.appendChild(metaDiv);

        // Handle Self-Destruct
        if (timerSeconds > 0) {
            const timerSpan = document.createElement('span');
            timerSpan.className = 'destruct-timer';
            timerSpan.innerHTML = ` <i class="fas fa-fire"></i> ${timerSeconds}s`;
            metaDiv.insertBefore(timerSpan, metaDiv.firstChild);

            let remaining = timerSeconds;
            const interval = setInterval(() => {
                remaining--;
                if (remaining > 0) {
                    timerSpan.innerHTML = ` <i class="fas fa-fire"></i> ${remaining}s`;
                } else {
                    clearInterval(interval);
                    // Add fade out animation class if defined in CSS, else just remove
                    msgDiv.style.opacity = '0';
                    msgDiv.style.transition = 'opacity 0.5s ease';
                    setTimeout(() => {
                        if(messagesContainer.contains(msgDiv)){
                            messagesContainer.removeChild(msgDiv);
                        }
                    }, 500);
                }
            }, 1000);
        }

        return msgDiv;
    }

    function sendMessage() {
        const text = messageInput.value.trim();
        if (text === '') return;

        const timerSeconds = parseInt(destructTimerSelect.value, 10);

        // Append sent message
        const msgEl = createMessageElement(text, true, timerSeconds);
        messagesContainer.appendChild(msgEl);

        // Scroll to bottom
        messagesContainer.scrollTop = messagesContainer.scrollHeight;

        // Clear input
        messageInput.value = '';

        // Simulate reply after 1.5 seconds if not in Mesh mode, or instant if Mesh
        const replyDelay = isMeshMode ? 500 : 1500;
        setTimeout(() => {
            const replyText = isMeshMode
                ? "[Mesh Node Relay] Received via Bluetooth."
                : "Encrypted response received.";

            const replyEl = createMessageElement(replyText, false, timerSeconds);
            messagesContainer.appendChild(replyEl);
            messagesContainer.scrollTop = messagesContainer.scrollHeight;
        }, replyDelay);
    }

    sendBtn.addEventListener('click', sendMessage);
    messageInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            sendMessage();
        }
    });
});
