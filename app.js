document.addEventListener('DOMContentLoaded', () => {
    // 1. Persistent Identity: Unique Universal Number (UUN)
    function getOrCreateUUN() {
        let storedUUN = localStorage.getItem('ultraLink_UUN');
        if (!storedUUN) {
            storedUUN = Math.floor(100000000000 + Math.random() * 900000000000).toString();
            localStorage.setItem('ultraLink_UUN', storedUUN);
        }
        return storedUUN;
    }

    const myUUN = getOrCreateUUN();
    const uunElement = document.getElementById('userUUN');
    if(uunElement) {
        uunElement.textContent = myUUN;
    }

    // Security / E2EE (AES-GCM)
    let sharedKey = null;

    async function generateKey() {
        return await window.crypto.subtle.generateKey(
            { name: "AES-GCM", length: 256 },
            true,
            ["encrypt", "decrypt"]
        );
    }

    async function exportKey(key) {
        const exported = await window.crypto.subtle.exportKey("jwk", key);
        return exported;
    }

    async function importKey(jwk) {
        return await window.crypto.subtle.importKey(
            "jwk",
            jwk,
            { name: "AES-GCM" },
            true,
            ["encrypt", "decrypt"]
        );
    }

    async function encryptMessage(text, key) {
        const enc = new TextEncoder();
        const iv = window.crypto.getRandomValues(new Uint8Array(12));
        const ciphertext = await window.crypto.subtle.encrypt(
            { name: "AES-GCM", iv: iv },
            key,
            enc.encode(text)
        );
        return {
            ciphertext: Array.from(new Uint8Array(ciphertext)),
            iv: Array.from(iv)
        };
    }

    async function decryptMessage(encryptedData, key) {
        // Because data is sent over WebRTC, the Arrays might become standard Objects/Arrays.
        // We must ensure they are Uint8Arrays before passing to subtle crypto.
        // Object.values works if it turned into an object, but if it remained an array, it's just the array.
        const ciphertextArr = Array.isArray(encryptedData.ciphertext) ? encryptedData.ciphertext : Object.values(encryptedData.ciphertext);
        const ivArr = Array.isArray(encryptedData.iv) ? encryptedData.iv : Object.values(encryptedData.iv);

        const ciphertext = new Uint8Array(ciphertextArr);
        const iv = new Uint8Array(ivArr);
        try {
            const decrypted = await window.crypto.subtle.decrypt(
                { name: "AES-GCM", iv: iv },
                key,
                ciphertext
            );
            const dec = new TextDecoder();
            return dec.decode(decrypted);
        } catch (e) {
            console.error("Decryption failed", e);
            return "[Decryption Error]";
        }
    }

    // P2P Setup
    let peer = null;
    let activeConnection = null;
    let lastConnectedPeerId = null;
    let reconnectInterval = null;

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

            // Auto-reconnect logic on network drop
            if (err.type === 'network' || err.type === 'peer-unavailable') {
                attemptReconnect();
            }
        });
    }

    function attemptReconnect() {
        if (!lastConnectedPeerId || (activeConnection && activeConnection.open)) return;

        if (!reconnectInterval) {
            addSystemMessage(`Connection lost. Auto-reconnecting to ${lastConnectedPeerId}...`);
            reconnectInterval = setInterval(() => {
                if (peer && !peer.disconnected && !activeConnection) {
                    console.log('Attempting auto-reconnect...');
                    const conn = peer.connect(lastConnectedPeerId);
                    handleConnection(conn);
                }
            }, 5000);
        }
    }

    function handleConnection(conn) {
        if (activeConnection && activeConnection.open) {
            // Already connected, reject new connection for this prototype
            conn.close();
            return;
        }

        activeConnection = conn;

        activeConnection.on('open', async () => {
            console.log('Connection established with:', activeConnection.peer);
            lastConnectedPeerId = activeConnection.peer;

            if (reconnectInterval) {
                clearInterval(reconnectInterval);
                reconnectInterval = null;
                addSystemMessage(`Reconnected successfully!`);
            }

            updateConnectionUI(activeConnection.peer);
            addSystemMessage(`P2P Connection established. Negotiating E2EE...`);

            // Generate and send key if we are the initiator.
            // Using a simple flag in metadata (set during connect) to determine initiator.
            if (!sharedKey && activeConnection.metadata && activeConnection.metadata.initiator) {
                sharedKey = await generateKey();
                const jwk = await exportKey(sharedKey);
                activeConnection.send({ type: 'key-exchange', key: jwk });
                addSystemMessage('E2EE AES-256-GCM Secured.');
            }
        });

        activeConnection.on('data', async (data) => {
            console.log('Received data type:', data.type || 'message');

            if (data.type === 'key-exchange') {
                sharedKey = await importKey(data.key);
                addSystemMessage('E2EE AES-256-GCM Secured.');
                return;
            }

        // Check if it's a game event
        if (data.isGameEvent && data.encrypted) {
            if (sharedKey) {
                const decryptedStr = await decryptMessage(data.encrypted, sharedKey);
                try {
                    const gameData = JSON.parse(decryptedStr);
                    handleGameData(gameData);
                } catch(e) {
                    console.error("Failed to parse game data", e);
                }
            }
            return;
        }

            // Handle destruct timer attached to incoming message
            const destructTimer = data.timer || 0;

            let messageText = data.text; // Fallback if not encrypted
            if (data.encrypted) {
                if (sharedKey) {
                    messageText = await decryptMessage(data.encrypted, sharedKey);
                } else {
                    messageText = "[Decryption Error: Key not available]";
                }
            }

            const msgEl = createMessageElement(messageText, false, destructTimer);
            messagesContainer.appendChild(msgEl);
            messagesContainer.scrollTop = messagesContainer.scrollHeight;
        });

        activeConnection.on('close', () => {
            console.log('Connection closed');
            addSystemMessage('Connection closed.');
            resetConnectionUI();
            activeConnection = null;
            attemptReconnect();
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
        const conn = peer.connect(targetId, { metadata: { initiator: true } });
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

    async function sendMessage() {
        const text = messageInput.value.trim();
        if (text === '') return;

        if (!activeConnection || !activeConnection.open) {
            alert("Not connected to a peer. Please connect first.");
            return;
        }

        if (!sharedKey) {
             alert("E2EE Key not negotiated yet. Please wait.");
             return;
        }

        const timerSeconds = parseInt(destructTimerSelect.value, 10);

        // Append sent message to local UI
        const msgEl = createMessageElement(text, true, timerSeconds);
        messagesContainer.appendChild(msgEl);
        messagesContainer.scrollTop = messagesContainer.scrollHeight;

        // Encrypt data before sending
        const encryptedPayload = await encryptMessage(text, sharedKey);

        // Send encrypted data over WebRTC Data Channel
        activeConnection.send({
            encrypted: encryptedPayload,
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

    // ----------------------------------------------------
    // 4D Runner Game Logic
    // ----------------------------------------------------
    const gameInviteBtn = document.getElementById('gameInviteBtn');
    const gameModal = document.getElementById('gameModal');
    const closeGameBtn = document.getElementById('closeGameBtn');
    const startGameBtn = document.getElementById('startGameBtn');
    const gameStatus = document.getElementById('gameStatus');
    const canvas = document.getElementById('runnerGameCanvas');
    const ctx = canvas ? canvas.getContext('2d') : null;
    const scoreP1El = document.getElementById('scoreP1');
    const scoreP2El = document.getElementById('scoreP2');

    let gameActive = false;
    let animationId;
    let myScore = 0;
    let opponentScore = 0;
    let amIHost = false;
    let isOpponentReady = false;
    let amIReady = false;

    // Game state variables
    let gameSpeed = 5;
    let obstacles = [];
    let frameCount = 0;

    const myPlayer = { x: 200, y: 300, w: 40, h: 40, dy: 0, jump: -15, color: '#00ffaa', isJumping: false };
    const oppPlayer = { x: 560, y: 300, w: 40, h: 40, color: '#ff0055', isJumping: false };
    const gravity = 0.8;
    const floorY = 300;

    function resetGame() {
        myScore = 0;
        opponentScore = 0;
        obstacles = [];
        frameCount = 0;
        gameSpeed = 5;

        myPlayer.x = amIHost ? 200 : 560;
        oppPlayer.x = amIHost ? 560 : 200;

        myPlayer.y = floorY;
        myPlayer.dy = 0;
        myPlayer.isJumping = false;
        oppPlayer.y = floorY;

        if (animationId) {
            cancelAnimationFrame(animationId);
            animationId = null;
        }

        updateScores();
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        drawGrid();
        drawPlayers();
    }

    async function sendGameMessage(payload) {
        if (!activeConnection || !activeConnection.open || !sharedKey) return;
        const jsonStr = JSON.stringify(payload);
        const encrypted = await encryptMessage(jsonStr, sharedKey);
        activeConnection.send({ encrypted: encrypted, isGameEvent: true });
    }

    function handleGameData(data) {
        if (data.type === 'invite') {
            gameModal.style.display = 'flex';
            gameStatus.textContent = 'Opponent invited you to play!';
            startGameBtn.textContent = 'Accept & Ready';
            amIHost = false;
            resetGame();
        } else if (data.type === 'ready') {
            isOpponentReady = true;
            gameStatus.textContent = 'Opponent is ready.';
            if (amIReady && amIHost) {
                startGame();
            }
        } else if (data.type === 'state') {
            // Receive opponent's y position
            oppPlayer.y = data.y;
            opponentScore = data.score;
            updateScores();
        } else if (data.type === 'spawn') {
            let startX = canvas.width / 2;
            let targetX = data.side === 'left' ? 150 : 650;
            obstacles.push({
                x: startX,
                y: 100,
                targetX: targetX,
                w: 10,
                h: 10,
                speed: gameSpeed,
                side: data.side,
                passed: false
            });
        } else if (data.type === 'start') {
            gameActive = true;
            gameStatus.textContent = 'GO!';
            resetGame();
            startGameLoop();
        } else if (data.type === 'gameover') {
            gameActive = false;
            cancelAnimationFrame(animationId);
            gameStatus.textContent = data.winner === myUUN ? 'You Win!' : 'You Lose!';
            startGameBtn.disabled = false;
            startGameBtn.textContent = 'Play Again';
            amIReady = false;
            isOpponentReady = false;
        }
    }

    if (gameInviteBtn) {
        gameInviteBtn.addEventListener('click', () => {
            if (!activeConnection || !activeConnection.open || !sharedKey) {
                alert("Connect securely to a peer first.");
                return;
            }
            amIHost = true;
            gameModal.style.display = 'flex';
            gameStatus.textContent = 'Waiting for opponent to ready up...';
            resetGame();
            sendGameMessage({ type: 'invite' });
        });
    }

    if (closeGameBtn) {
        closeGameBtn.addEventListener('click', () => {
            gameModal.style.display = 'none';
            gameActive = false;
            cancelAnimationFrame(animationId);
        });
    }

    if (startGameBtn) {
        startGameBtn.addEventListener('click', () => {
            amIReady = true;
            startGameBtn.disabled = true;
            startGameBtn.textContent = 'Waiting...';
            sendGameMessage({ type: 'ready' });
            if (isOpponentReady && amIHost) {
                startGame();
            } else {
                gameStatus.textContent = 'Waiting for opponent...';
            }
        });
    }

    function startGame() {
        gameActive = true;
        gameStatus.textContent = 'GO!';
        if (amIHost) {
            sendGameMessage({ type: 'start' });
        }
        resetGame();
        startGameLoop();
    }

    // Input handling
    document.addEventListener('keydown', (e) => {
        if (!gameActive) return;
        if (e.code === 'Space' || e.code === 'ArrowUp') {
            e.preventDefault();
            if (!myPlayer.isJumping) {
                myPlayer.dy = myPlayer.jump;
                myPlayer.isJumping = true;
            }
        }
    });

    function drawGrid() {
        ctx.strokeStyle = 'rgba(0, 255, 170, 0.2)';
        ctx.lineWidth = 2;
        // Pseudo 3D perspective lines
        ctx.beginPath();
        for(let i = 0; i <= canvas.width; i += 100) {
            ctx.moveTo(canvas.width / 2, 100);
            ctx.lineTo(i, canvas.height);
        }
        ctx.stroke();

        // Horizon
        ctx.strokeStyle = 'var(--accent-color)';
        ctx.beginPath();
        ctx.moveTo(0, floorY + myPlayer.h);
        ctx.lineTo(canvas.width, floorY + myPlayer.h);
        ctx.stroke();
    }

    function drawPlayers() {
        // Opponent
        ctx.fillStyle = oppPlayer.color;
        ctx.shadowBlur = 15;
        ctx.shadowColor = oppPlayer.color;
        ctx.fillRect(oppPlayer.x, oppPlayer.y, oppPlayer.w, oppPlayer.h);

        // Me
        ctx.fillStyle = myPlayer.color;
        ctx.shadowBlur = 15;
        ctx.shadowColor = myPlayer.color;
        ctx.fillRect(myPlayer.x, myPlayer.y, myPlayer.w, myPlayer.h);

        ctx.shadowBlur = 0; // reset
    }

    function spawnObstacle() {
        // Obstacles moving towards camera
        let side = Math.random() > 0.5 ? 'left' : 'right';
        let startX = canvas.width / 2;
        let targetX = side === 'left' ? 150 : 650;

        obstacles.push({
            x: startX,
            y: 100,
            targetX: targetX,
            w: 10,
            h: 10,
            speed: gameSpeed,
            side: side,
            passed: false
        });

        if (amIHost) {
            sendGameMessage({ type: 'spawn', side: side });
        }
    }

    function updateObstacles() {
        if (amIHost && frameCount % 90 === 0) {
            spawnObstacle();
        }

        for (let i = 0; i < obstacles.length; i++) {
            let obs = obstacles[i];

            // Move obstacle towards camera (down and outwards)
            obs.y += obs.speed;

            // Calculate x progression based on y progression
            let progress = (obs.y - 100) / (canvas.height - 100);
            obs.x = (canvas.width / 2) + (obs.targetX - (canvas.width / 2)) * progress;

            // Grow size for 3D effect
            obs.w = 10 + (progress * 40);
            obs.h = 10 + (progress * 40);

            // Draw obstacle
            ctx.fillStyle = '#ff9f00';
            ctx.fillRect(obs.x - obs.w/2, obs.y - obs.h, obs.w, obs.h);

            // Collision detection for my player only
            let myHitbox = { x: myPlayer.x, y: myPlayer.y, w: myPlayer.w, h: myPlayer.h };
            let obsHitbox = { x: obs.x - obs.w/2, y: obs.y - obs.h, w: obs.w, h: obs.h };

            if (
                myHitbox.x < obsHitbox.x + obsHitbox.w &&
                myHitbox.x + myHitbox.w > obsHitbox.x &&
                myHitbox.y < obsHitbox.y + obsHitbox.h &&
                myHitbox.y + myHitbox.h > obsHitbox.y
            ) {
                // Collision!
                gameOver();
            }

            if (obs.y > canvas.height && !obs.passed) {
                obs.passed = true;
                myScore += 10;
            }
        }

        // Remove passed obstacles
        obstacles = obstacles.filter(obs => obs.y < canvas.height + 50);
    }

    function updateScores() {
        scoreP1El.textContent = myScore;
        scoreP2El.textContent = opponentScore;
    }

    function gameOver() {
        gameActive = false;
        cancelAnimationFrame(animationId);
        gameStatus.textContent = 'You Crashed! You Lose.';
        startGameBtn.disabled = false;
        startGameBtn.textContent = 'Play Again';
        amIReady = false;
        isOpponentReady = false;
        sendGameMessage({ type: 'gameover', winner: lastConnectedPeerId });
    }

    function startGameLoop() {
        if (!gameActive) return;

        // Clear canvas with trail effect
        ctx.fillStyle = 'rgba(0, 0, 0, 0.3)';
        ctx.fillRect(0, 0, canvas.width, canvas.height);

        // Update player physics
        myPlayer.dy += gravity;
        myPlayer.y += myPlayer.dy;
        if (myPlayer.y > floorY) {
            myPlayer.y = floorY;
            myPlayer.dy = 0;
            myPlayer.isJumping = false;
        }

        drawGrid();
        updateObstacles();
        drawPlayers();
        updateScores();

        frameCount++;
        if (frameCount % 600 === 0) gameSpeed += 1; // Increase speed over time

        // Send state to opponent
        if (frameCount % 3 === 0) { // Throttle sending to ~20fps
            sendGameMessage({ type: 'state', y: myPlayer.y, score: myScore });
        }

        animationId = requestAnimationFrame(startGameLoop);
    }

    // Bootstrap PeerJS
    initPeer();
});
