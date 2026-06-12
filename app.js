import * as THREE from 'three';
import { PointerLockControls } from 'three/addons/controls/PointerLockControls.js';

const scene = new THREE.Scene();
scene.background = new THREE.Color(0x87ceeb); // Sky blue
scene.fog = new THREE.Fog(0x87ceeb, 0, 750);

const camera = new THREE.PerspectiveCamera(75, window.innerWidth / window.innerHeight, 1, 1000);
camera.position.y = 10;

const renderer = new THREE.WebGLRenderer({ antialias: true });
renderer.setPixelRatio(window.devicePixelRatio);
renderer.setSize(window.innerWidth, window.innerHeight);
document.body.appendChild(renderer.domElement);

// Lighting
const light = new THREE.HemisphereLight(0xeeeeff, 0x777788, 0.75);
light.position.set(0.5, 1, 0.75);
scene.add(light);

const dirLight = new THREE.DirectionalLight(0xffffff, 0.5);
dirLight.position.set(100, 100, 50);
dirLight.castShadow = true;
scene.add(dirLight);
renderer.shadowMap.enabled = true;

// Ground
const groundGeometry = new THREE.PlaneGeometry(2000, 2000, 100, 100);
groundGeometry.rotateX(-Math.PI / 2);
const groundMaterial = new THREE.MeshLambertMaterial({ color: 0x55aa55 }); // Green grass
const ground = new THREE.Mesh(groundGeometry, groundMaterial);
ground.receiveShadow = true;
scene.add(ground);

// Obstacles/Buildings
const buildings = [];
const boxGeometry = new THREE.BoxGeometry(20, 40, 20);
for (let i = 0; i < 50; i++) {
    const boxMaterial = new THREE.MeshLambertMaterial({ color: 0x888888 }); // Grey buildings
    const box = new THREE.Mesh(boxGeometry, boxMaterial);

    box.position.x = Math.floor(Math.random() * 20 - 10) * 20;
    box.position.y = 20; // Half of height to sit on ground
    box.position.z = Math.floor(Math.random() * 20 - 10) * 20;

    box.castShadow = true;
    box.receiveShadow = true;
    scene.add(box);
    buildings.push(box);
}

// Enemies (Targets)
const enemies = [];
const enemyGeometry = new THREE.CylinderGeometry(2, 2, 10, 16); // Cylinder shaped enemies
for (let i = 0; i < 20; i++) {
    const enemyMaterial = new THREE.MeshLambertMaterial({ color: 0xff0000 }); // Red enemies
    const enemy = new THREE.Mesh(enemyGeometry, enemyMaterial);

    enemy.position.x = Math.floor(Math.random() * 10 - 5) * 20;
    enemy.position.y = 5; // Half of height
    enemy.position.z = Math.floor(Math.random() * 10 - 5) * 20;

    enemy.castShadow = true;
    enemy.receiveShadow = true;
    scene.add(enemy);
    enemies.push(enemy);
}

// Weapon Model
const gunGeometry = new THREE.BoxGeometry(1, 1, 4);
const gunMaterial = new THREE.MeshLambertMaterial({ color: 0x333333 });
const gun = new THREE.Mesh(gunGeometry, gunMaterial);
gun.position.set(1.5, -1, -3); // positioned relative to camera
camera.add(gun);
scene.add(camera); // ensure camera is in the scene so children are rendered

// Controls
const controls = new PointerLockControls(camera, document.body);
const blocker = document.getElementById('blocker');
const instructions = document.getElementById('instructions');

instructions.addEventListener('click', function () {
    controls.lock();
});

controls.addEventListener('lock', function () {
    instructions.style.display = 'none';
    blocker.style.display = 'none';
});

controls.addEventListener('unlock', function () {
    blocker.style.display = 'flex';
    instructions.style.display = '';
});
scene.add(controls.getObject());

// Movement State
let moveForward = false;
let moveBackward = false;
let moveLeft = false;
let moveRight = false;
let canJump = false;

const velocity = new THREE.Vector3();
const direction = new THREE.Vector3();

const onKeyDown = function (event) {
    switch (event.code) {
        case 'ArrowUp':
        case 'KeyW':
            moveForward = true;
            break;
        case 'ArrowLeft':
        case 'KeyA':
            moveLeft = true;
            break;
        case 'ArrowDown':
        case 'KeyS':
            moveBackward = true;
            break;
        case 'ArrowRight':
        case 'KeyD':
            moveRight = true;
            break;
        case 'Space':
            if (canJump === true) velocity.y += 350;
            canJump = false;
            break;
    }
};

const onKeyUp = function (event) {
    switch (event.code) {
        case 'ArrowUp':
        case 'KeyW':
            moveForward = false;
            break;
        case 'ArrowLeft':
        case 'KeyA':
            moveLeft = false;
            break;
        case 'ArrowDown':
        case 'KeyS':
            moveBackward = false;
            break;
        case 'ArrowRight':
        case 'KeyD':
            moveRight = false;
            break;
    }
};

document.addEventListener('keydown', onKeyDown);
document.addEventListener('keyup', onKeyUp);

// Raycaster for shooting
const raycaster = new THREE.Raycaster();
const centerVector = new THREE.Vector2(0, 0); // Center of the screen

document.addEventListener('click', () => {
    if (controls.isLocked) {
        // Simple recoil effect
        gun.position.z = -2.5;
        setTimeout(() => { gun.position.z = -3; }, 50);

        raycaster.setFromCamera(centerVector, camera);

        // Test intersections against enemies
        const intersects = raycaster.intersectObjects(enemies);

        if (intersects.length > 0) {
            const hitEnemy = intersects[0].object;
            // Remove the hit enemy from the scene
            scene.remove(hitEnemy);

            // Remove from array
            const index = enemies.indexOf(hitEnemy);
            if (index > -1) {
                enemies.splice(index, 1);
            }

            console.log("Hit! Enemies remaining: " + enemies.length);
        }
    }
});

let prevTime = performance.now();

// Window resize handling
window.addEventListener('resize', onWindowResize);
function onWindowResize() {
    camera.aspect = window.innerWidth / window.innerHeight;
    camera.updateProjectionMatrix();
    renderer.setSize(window.innerWidth, window.innerHeight);
}

function animate() {
    requestAnimationFrame(animate);

    const time = performance.now();

    if (controls.isLocked === true) {
        const delta = (time - prevTime) / 1000;

        velocity.x -= velocity.x * 10.0 * delta;
        velocity.z -= velocity.z * 10.0 * delta;
        velocity.y -= 9.8 * 100.0 * delta; // 100.0 = mass

        direction.z = Number(moveForward) - Number(moveBackward);
        direction.x = Number(moveRight) - Number(moveLeft);
        direction.normalize(); // this ensures consistent movements in all directions

        if (moveForward || moveBackward) velocity.z -= direction.z * 400.0 * delta;
        if (moveLeft || moveRight) velocity.x -= direction.x * 400.0 * delta;

        controls.moveRight(-velocity.x * delta);
        controls.moveForward(-velocity.z * delta);

        controls.getObject().position.y += (velocity.y * delta); // new behavior

        if (controls.getObject().position.y < 10) {
            velocity.y = 0;
            controls.getObject().position.y = 10;
            canJump = true;
        }
    }

    prevTime = time;

    renderer.render(scene, camera);
}

animate();
