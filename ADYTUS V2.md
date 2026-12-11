The design document for what's to come for adytus

So adytus is working and it's nice, but the model of the deployment and how it works and a lot of other things in the frontend needs to be slightly reworked.

This is just going to be a stream of thoughts that i need to be concretized further down the road

First, if you go to adytus.ai it often will show an API error first and then it loads the login page. we need to like make that doesn't happen.


Now what we are preparing is the BIG update. Adytus 1.3

So, what I want is that we have notices as well for user who just logged in and tell them "What's new in adytus 1.3" all with the banner and "don't show me this again".

For the homepage, we need to rework it, it looks boring because it's just a login page and more. I think we can have like "2026 e-sport team aesthetic but focus on like black and white"

"C:\Users\Gec\Downloads\f60b5da56a83716913b8e19c1cf77f92.jpg"

"C:\Users\Gec\Downloads\59603083f616e1972cbae47bb6a4e14b.jpg"

And then add stuff like. AI is cool, but are you sure it's safe?

Why are we doing this? It's because we got into the finalists of the NEAR.ai hackathon competition and we want to solidify some features further down the road.

Current big trend on twitter is Post-Quantum crypto because there's some rumors that RSA might be cracked.  So we need to tell that adytus got stronger encryption algorithm and probably we need to make some sort of Whitepaper on how Adytus works.

I think we also need to like invent some way in which inferencing can be fully "trusted verified secure transit" and "is end to end". Adytus will have plans for having it's own Intel Trusted Platform and Nvidia secure inferencing by it's own.

So Adytus as a product is kind of almost just like openwebui, but it should be better.

Now, what is adytus lacking?

It lacks company SSO, simple local setup like a linux install script that just plugs into ollama. Because it needs to be a generalist. But when deployed, it can be configured to use NEAR, which what the current production use. So I think going forward if it's a near model, a model can have badges and we specifically hardcode like NEAR as a provider and we can set it to show a badge if it's powered by near. So yes internally on the go code we have a secure model and an insecure model but secure inferencing and whatnot.

Another model that we need to fix is payment. If you are hosting locally, then we can just disable payment entirely. So yes local installation can have payments disabled. But if we are deploying it we can have payments. And let's make the payment adapter in the backend easy to implement and easy to override. We have crypto payments, but we also need to adapterize it so that in the future I can implement things such as QRIS payments.

We need an encryption status settings that shows like The Client, The Server, The Inferencing GPU, The Chat Storage. So we can like tell the user it's secure.

Ooooh another thing that my business partner wants to implement on Adytus is organization/and business payment. So we can have one account, setup an organization, and set like a shared quota usage, but also we can share files in between. So shared files are encrypted but with a shared key. So that's complicated but doable. We need email inviting, and probably an email server/outbox in the backend system but something that just sends email on the database for now. Not going to plug it into postmark or anything.

An org in adytus can like share files and give extra context settings to the model. Like one usecase that my partner wants is having a powerpoint template. Then in chat templates of that personal user or org we can say if tasked with making a powerpoint then please use this template. Policies can be applied org wide or just personal.

So yes RBAC features.


What my business partner says
> Bette to have the data downloadable int the end of chat.. now it's in the middle so a bit hard to find the downloadable file

![alt text](image.png)

> Now it's here in the middle of the chat
![alt text](image-1.png)

I think it's referring to the positioning being awkward, and each chat attachments should be downloadable, and each chat should be exportable.

For the promotional video, he got some feedback


![alt text](image-2.png)

[03/12/2026 10:59] Yohei: [ Photo ]

On this part, is it possible to like show it created Excel chart & PowerPoint?
[03/12/2026 11:02] Yohei: "Your confidential data stays private and secure, even while being processed by AI."
