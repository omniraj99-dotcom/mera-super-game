document.addEventListener('DOMContentLoaded', () => {
    // 1. Generate and Set Unique Universal Number (UUN)
    function generateUUN() {
        return Math.floor(100000000000 + Math.random() * 900000000000).toString();
    }

    const myUUN = generateUUN();
    const uunElement = document.getElementById('userUUN');
    if(uunElement) {
        uunElement.textContent = myUUN;
    }

    // P2P Setup
    let peer = null;
    let activeConnection = null;

    const targetUUNInput = document.getElementById('targetUUNInput');
    const connectBtn = document.getElementById('connectBtn');

    // UI Elements for status updates
    const connectionDot = document.getElementById('connectionDot');
    const connectionText = document.getElementById('connectionText');
    const headerPeerName = document.getElementById('headerPeerName');
    const activeChatName = document.getElementById('activeChatName');
    const activeChatStatus = document.getElementById('activeChatStatus');
    const activeChatAvatar = document.getElementById('activeChatAvatar');
    const headerAvatar = document.getElementById('headerAvatar');

    // Initialize PeerJS with the user's UUN
    function initPeer() {
        // Using default PeerJS cloud server for signaling
        peer = new Peer(myUUN);

        peer.on('open', (id) => {
            console.log('My peer ID is: ' + id);
            addSystemMessage(`UUN Address Registered: ${id}`);
        });

        peer.on('connection', (conn) => {
            console.log('Incoming connection from: ' + conn.peer);
            // Accept connection
            handleConnection(conn);
        });

        peer.on('error', (err) => {
            console.error('Peer error:', err);
            addSystemMessage(`Error: ${err.type}`);
            resetConnectionUI();
        });
    }

    function handleConnection(conn) {
        if (activeConnection && activeConnection.open) {
            // Already connected, reject new connection for this prototype
            conn.close();
            return;
        }

        activeConnection = conn;

        activeConnection.on('open', () => {
            console.log('Connection established with:', activeConnection.peer);
            updateConnectionUI(activeConnection.peer);
            addSystemMessage(`Secure P2P Connection established with ${activeConnection.peer}`);
        });

        activeConnection.on('data', (data) => {
            console.log('Received data:', data);

            // Handle destruct timer attached to incoming message
            const destructTimer = data.timer || 0;
            const msgEl = createMessageElement(data.text, false, destructTimer);
            messagesContainer.appendChild(msgEl);
            messagesContainer.scrollTop = messagesContainer.scrollHeight;
        });

        activeConnection.on('close', () => {
            console.log('Connection closed');
            addSystemMessage('Connection closed.');
            resetConnectionUI();
            activeConnection = null;
        });
    }

    // Connect to another peer
    connectBtn.addEventListener('click', () => {
        const targetId = targetUUNInput.value.trim();
        if (!targetId || targetId === myUUN) {
            alert('Please enter a valid target UUN (different from yours).');
            return;
        }

        if (activeConnection && activeConnection.open) {
            activeConnection.close();
        }

        addSystemMessage(`Attempting to connect to ${targetId}...`);
        const conn = peer.connect(targetId);
        handleConnection(conn);
    });

    // UI State Management
    function updateConnectionUI(peerId) {
        connectionDot.className = 'status-dot online';
        connectionText.textContent = 'Online (P2P E2EE)';

        const shortId = `Peer-${peerId.substring(0, 4)}`;
        headerPeerName.textContent = peerId;
        activeChatName.textContent = peerId;
        activeChatStatus.textContent = 'Connected securely.';

        const avatarUrl = `https://ui-avatars.com/api/?name=${shortId}&background=random`;
        activeChatAvatar.src = avatarUrl;
        headerAvatar.src = avatarUrl;
    }

    function resetConnectionUI() {
        connectionDot.className = 'status-dot offline';
        connectionText.textContent = 'Disconnected';
        headerPeerName.textContent = 'Direct Connection (P2P)';
        activeChatName.textContent = 'Waiting for connection...';
        activeChatStatus.textContent = 'Your UUN acts as your address.';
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

    // Network Toggle (Visual only for now since we use WebRTC)
    const networkToggleBtn = document.getElementById('networkToggle');
    let isMeshMode = false;
    networkToggleBtn.addEventListener('click', () => {
        isMeshMode = !isMeshMode;
        if (isMeshMode) {
            networkToggleBtn.innerHTML = '<i class="fas fa-project-diagram"></i>';
            networkToggleBtn.style.color = 'var(--mesh-color)';
            if(activeConnection) connectionText.textContent = 'Mesh Relay Active (P2P)';
        } else {
            networkToggleBtn.innerHTML = '<i class="fas fa-wifi"></i>';
            networkToggleBtn.style.color = '';
            if(activeConnection) connectionText.textContent = 'Online (P2P E2EE)';
        }
    });

    // Messaging and Auto-Delete
    const messageInput = document.getElementById('messageInput');
    const sendBtn = document.getElementById('sendBtn');
    const messagesContainer = document.getElementById('messagesContainer');
    const destructTimerSelect = document.getElementById('destructTimer');

    function formatTime(date) {
        let hours = date.getHours();
        let minutes = date.getMinutes();
        const ampm = hours >= 12 ? 'PM' : 'AM';
        hours = hours % 12;
        hours = hours ? hours : 12;
        minutes = minutes < 10 ? '0' + minutes : minutes;
        return hours + ':' + minutes + ' ' + ampm;
    }

    function addSystemMessage(text) {
        const sysDiv = document.createElement('div');
        sysDiv.className = 'system-message';
        sysDiv.textContent = text;
        messagesContainer.appendChild(sysDiv);
        messagesContainer.scrollTop = messagesContainer.scrollHeight;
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

        if (!activeConnection || !activeConnection.open) {
            alert("Not connected to a peer. Please connect first.");
            return;
        }

        const timerSeconds = parseInt(destructTimerSelect.value, 10);

        // Append sent message to local UI
        const msgEl = createMessageElement(text, true, timerSeconds);
        messagesContainer.appendChild(msgEl);
        messagesContainer.scrollTop = messagesContainer.scrollHeight;

        // Send data over WebRTC Data Channel
        activeConnection.send({
            text: text,
            timer: timerSeconds
        });

        // Clear input
        messageInput.value = '';
    }

    sendBtn.addEventListener('click', sendMessage);
    messageInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            sendMessage();
        }
    });

    // Bootstrap PeerJS
    initPeer();
});
